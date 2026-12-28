package meta

import (
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/zegl/kube-score/domain"
	"github.com/zegl/kube-score/score/checks"
	"github.com/zegl/kube-score/scorecard"
)

func Register(allChecks *checks.Checks) {
	allChecks.RegisterMetaCheck("Label values", "Validates label values", validateLabelValues)
}

func validateLabelValues(meta domain.BothMeta) (score scorecard.TestScore, err error) {
	score.Grade = scorecard.GradeAllOK
	for key, value := range meta.ObjectMeta.Labels {
		if len(validation.IsValidLabelValue(value)) > 0 {
			score.Grade = scorecard.GradeCritical
			score.AddComment(key, "Invalid label value", "The label value is invalid, and will not be accepted by Kubernetes")
		}
	}
	return
}
