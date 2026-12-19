package step_test

import (
	"testing"

	"krakit-backend/internal/modules/step"
)

func TestUpdateStepRequestPartialFields(t *testing.T) {
	status := true
	req := &step.UpdateStepRequest{Status: &status}
	fields := req.ToFields()

	if len(fields) != 1 {
		t.Fatalf("expected 1 field, got %d: %v", len(fields), fields)
	}
	if _, hasName := fields["name"]; hasName {
		t.Fatal("omitted 'name' field must not be included in PATCH updates")
	}
	if fields["status"] != true {
		t.Fatalf("expected status=true, got %v", fields["status"])
	}
}
