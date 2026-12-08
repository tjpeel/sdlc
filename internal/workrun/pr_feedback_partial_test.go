package workrun

import (
	"strings"
	"testing"
)

func TestFeedbackAssessmentAllowsPartialCorrectionEvidence(t *testing.T) {
	a := PRFeedbackAssessment{ID: "inline:1", Fingerprint: strings.Repeat("a", 64), Disposition: "unaddressable", Reason: "Partially addressed; decision needed", Commits: []string{strings.Repeat("b", 40)}}
	if err := validateFeedbackAssessment(a); err != nil {
		t.Fatalf("partial correction evidence rejected: %v", err)
	}
	a.Disposition = "no_change"
	if err := validateFeedbackAssessment(a); err == nil {
		t.Fatal("no_change must not claim correction commits")
	}
	a.Disposition = "addressed"
	a.Commits = nil
	if err := validateFeedbackAssessment(a); err == nil {
		t.Fatal("addressed must claim a correction commit")
	}
}
