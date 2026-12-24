// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestFindByID(t *testing.T) {
	for _, body := range []string{
		`[{"recordId":1},{"recordId":2,"name":"match"}]`,
		`{"items":[{"recordId":"2","name":"match"}]}`,
		`{"recordId":"2","name":"match"}`,
	} {
		result, err := FindByID(gjson.Parse(body), "recordId", "2")
		if err != nil || result.Get("name").String() != "match" {
			t.Errorf("FindByID(%s) = %s, %v", body, result, err)
		}
	}
}

func TestFindByIDRejectsMalformedResponses(t *testing.T) {
	for _, body := range []string{`[`, `{"items":[]`, `null`, `{"items":null}`, `{}`, `[{"name":"unknown"}]`, `[{"id":null}]`} {
		if _, err := FindByID(gjson.Parse(body), "id", "2"); err == nil {
			t.Errorf("malformed response %s treated as a missing object", body)
		}
	}
}
