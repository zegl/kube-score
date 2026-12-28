package score

import (
	"testing"

	"github.com/zegl/kube-score/scorecard"
)

func TestLabelValueMaxLength(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "label-value-63-characters.yaml", "Label values", scorecard.GradeAllOK)
}

func TestLabelValueTooLong(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "label-value-64-characters.yaml", "Label values", scorecard.GradeCritical)
}
