// Copyright © 2024 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-meraki"
)

// deviceNotReadyCodes are the status codes that mean "not ready yet" for a
// device that was just claimed into a network:
//   - 404: the device isn't found, for up to about 10 minutes after it was
//     claimed into an organization on another shard, also after it has
//     already returned 200;
//   - 308: the request is redirected to another shard.
//
// 400 "Device does not belong to a network" also means "not ready yet" (see
// deviceNotReadyMessage), but other 400 errors don't.
var deviceNotReadyCodes = []int{404, 308}

const deviceNotReadyMessage = "Device does not belong to a network"

// DeviceCreateClient makes the create request of device-scoped resources
// (/devices/{serial}/...), retrying it while the device isn't ready after a
// claim, until timeout has passed, with the client's exponential backoff.
type DeviceCreateClient struct {
	// client doesn't retry deviceNotReadyCodes itself, so that there is a
	// single backoff sequence for them (5xx and 429 are still retried by
	// the client as usual), and doesn't follow redirects. It shares the
	// rate limiter, mutex and HTTP transport with the provider's client.
	client *meraki.Client
	// backoff is only used for its Backoff method.
	backoff *meraki.Client
	timeout time.Duration
}

func newDeviceCreateClient(client *meraki.Client, timeout time.Duration) DeviceCreateClient {
	if timeout <= 0 {
		return DeviceCreateClient{client: client}
	}
	c := *client
	c.RetryOnErrorCodes = slices.DeleteFunc(slices.Clone(c.RetryOnErrorCodes), func(code int) bool {
		return slices.Contains(deviceNotReadyCodes, code)
	})
	// Go's HTTP client doesn't send the Authorization header when following
	// a redirect to another host, so a followed redirect to another shard
	// fails with 401 "Invalid API key". Retry the redirect (308) instead, as
	// it is not clear whether the request would work as intended when the
	// redirect is followed.
	h := *client.HttpClient
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.HttpClient = &h
	b := *client
	b.MaxRetries = math.MaxInt32 // the timeout determines when to stop instead
	return DeviceCreateClient{client: &c, backoff: &b, timeout: timeout}
}

// Get is client.Get, retried while the device isn't ready.
func (r DeviceCreateClient) Get(ctx context.Context, path string) (meraki.Res, error) {
	return r.do(ctx, func(c *meraki.Client) (meraki.Res, error) { return c.Get(path) })
}

// Put is client.Put, retried while the device isn't ready.
func (r DeviceCreateClient) Put(ctx context.Context, path, data string) (meraki.Res, error) {
	return r.do(ctx, func(c *meraki.Client) (meraki.Res, error) { return c.Put(path, data) })
}

// Post is client.Post, retried while the device isn't ready.
func (r DeviceCreateClient) Post(ctx context.Context, path, data string) (meraki.Res, error) {
	return r.do(ctx, func(c *meraki.Client) (meraki.Res, error) { return c.Post(path, data) })
}

func (r DeviceCreateClient) do(ctx context.Context, fn func(c *meraki.Client) (meraki.Res, error)) (meraki.Res, error) {
	deadline := time.Now().Add(r.timeout)
	for attempt := 0; ; attempt++ {
		res, err := fn(r.client)
		if err == nil || r.backoff == nil || !isDeviceNotReady(err) || time.Now().After(deadline) {
			return res, err
		}
		tflog.Debug(ctx, fmt.Sprintf("Device not ready (%s), retrying until %s (attempt %d)", err, deadline.Format(time.RFC3339), attempt+1))
		r.backoff.Backoff(attempt)
	}
}

func isDeviceNotReady(err error) bool {
	msg := err.Error()
	for _, code := range deviceNotReadyCodes {
		if strings.Contains(msg, fmt.Sprintf("StatusCode %d", code)) {
			return true
		}
	}
	return strings.Contains(msg, "StatusCode 400") && strings.Contains(msg, deviceNotReadyMessage)
}
