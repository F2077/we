package conformance

import (
	"testing"

	"github.com/F2077/we/conformance/internal/review"
)

func TestReviewDimensionSetsMatchWorkflow(t *testing.T) {
	if err := review.VerifyDimensionSets(root); err != nil {
		t.Fatal(err)
	}
}

func TestReviewWorkflowStructure(t *testing.T) {
	if err := review.VerifyWorkflow(root); err != nil {
		t.Fatal(err)
	}
}
