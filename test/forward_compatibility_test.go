// Responses from an API newer than the SDK still decode (B226): the API's
// versioning policy treats new fields and new enum values as additive.
package test

import (
	"encoding/json"
	"testing"

	linkbreakers "github.com/linkbreakers-com/linkbreakers-go"
)

func TestUnknownFieldInAModelWithRequiredPropertiesIsIgnored(t *testing.T) {
	var steps linkbreakers.ListWorkflowStepsResponse
	err := json.Unmarshal([]byte(`{"workflowSteps":[{"id":"a","payload":{"messagePage":{
		"title":"Hi","navigationType":"MESSAGE_PAGE_NAVIGATION_TYPE_BUTTON","someNewField":1}}}]}`), &steps)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := steps.WorkflowSteps[0].Payload.MessagePage.GetTitle(); got != "Hi" {
		t.Fatalf("title = %q, want Hi", got)
	}
}

func TestRequiredPropertyIsStillRequired(t *testing.T) {
	var page linkbreakers.MessagePagePayload
	if err := json.Unmarshal([]byte(`{"navigationType":"MESSAGE_PAGE_NAVIGATION_TYPE_BUTTON"}`), &page); err == nil {
		t.Fatal("decoded a message page without its required title")
	}
}

func TestUnknownEnumValueIsKept(t *testing.T) {
	var media linkbreakers.ListMediaResponse
	err := json.Unmarshal([]byte(`{"media":[{"id":"m1","status":"STATUS_READY"},{"id":"m2","status":"STATUS_SOMETHING_NEW"}]}`), &media)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	known, unknown := media.Media[0].GetStatus(), media.Media[1].GetStatus()
	if known != linkbreakers.MEDIASTATUS_STATUS_READY || !known.IsValid() {
		t.Fatalf("known status = %q", known)
	}
	if unknown != "STATUS_SOMETHING_NEW" || unknown.IsValid() {
		t.Fatalf("unknown status = %q, valid %v", unknown, unknown.IsValid())
	}
	out, err := json.Marshal(media.Media[1])
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if want := `{"id":"m2","status":"STATUS_SOMETHING_NEW"}`; string(out) != want {
		t.Fatalf("encoded %s, want %s", out, want)
	}
}

func TestUnknownInlineEnumValueIsKept(t *testing.T) {
	var steps linkbreakers.ListWorkflowStepsResponse
	err := json.Unmarshal([]byte(`{"workflowSteps":[{"id":"b","eventAction":"EVENT_ACTION_SOMETHING_NEW"}]}`), &steps)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := steps.WorkflowSteps[0].GetEventAction(); got != "EVENT_ACTION_SOMETHING_NEW" {
		t.Fatalf("eventAction = %q", got)
	}
}
