// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"fmt"

	"github.com/tidwall/gjson"
)

// FindByID returns an absent result only when a well-formed list has no match.
// Unexpected responses must not cause Terraform to forget a managed resource.
func FindByID(result gjson.Result, key, id string) (gjson.Result, error) {
	if !gjson.Valid(result.Raw) {
		return gjson.Result{}, fmt.Errorf("invalid JSON in list response")
	}
	if items := result.Get("items"); items.Exists() {
		result = items
	} else if result.IsObject() && result.Get(key).String() == id && id != "" {
		// Name queries may have already selected the object.
		return result, nil
	}
	if !result.IsArray() || id == "" {
		return gjson.Result{}, fmt.Errorf("expected a list of objects and a non-empty ID")
	}
	var match gjson.Result
	var err error
	result.ForEach(func(_, item gjson.Result) bool {
		itemID := item.Get(key)
		if itemID.String() == "" || (itemID.Type != gjson.String && itemID.Type != gjson.Number) {
			err = fmt.Errorf("expected each object to have a %q identifier", key)
			return false
		}
		if itemID.String() == id {
			match = item
			return false
		}
		return true
	})
	return match, err
}
