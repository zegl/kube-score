package score

import (
	"testing"

	"github.com/zegl/kube-score/scorecard"
)

func TestIngressTargetsService(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-targets-service.yaml", "Ingress targets Service", scorecard.GradeAllOK)
}

func TestIngressTargetsServiceNoMatch(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-targets-service-no-match.yaml", "Ingress targets Service", scorecard.GradeCritical)
}

func TestNetworkingIngressV1beta1TargetsService(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-networkingv1beta1-targets-service.yaml", "Ingress targets Service", scorecard.GradeAllOK)
}

func TestNetworkingIngressV1beta1TargetsServiceNoMatch(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-networkingv1beta1-targets-service-no-match.yaml", "Ingress targets Service", scorecard.GradeCritical)
}

func TestNetworkingIngressV1TargetsService(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-networkingv1-targets-service.yaml", "Ingress targets Service", scorecard.GradeAllOK)
}

func TestNetworkingIngressV1TargetsServiceNoMatch(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-networkingv1-targets-service-no-match.yaml", "Ingress targets Service", scorecard.GradeCritical)
}

func TestIngressDefaultBackend(t *testing.T) {
	t.Parallel()
	for file, grade := range map[string]scorecard.Grade{
		"ingress-networkingv1-default-backend.yaml":               scorecard.GradeAllOK,
		"ingress-networkingv1-default-backend-resource.yaml":      scorecard.GradeAllOK,
		"ingress-networkingv1-default-backend-no-match.yaml":      scorecard.GradeCritical,
		"ingress-networkingv1beta1-default-backend-no-match.yaml": scorecard.GradeCritical,
		"ingress-default-backend-no-match.yaml":                   scorecard.GradeCritical,
	} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			testExpectedScore(t, file, "Ingress targets Service", grade)
		})
	}
}

func TestNetworkPolicyV1InvalidBackend(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress-v1-invalid-backend.yaml", "Ingress targets Service", scorecard.GradeCritical)
}

func TestIngressNoPanicIssue363(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress_issue363.yaml", "Ingress targets Service", scorecard.GradeCritical)
}

func TestIngressNoPanicIssue388(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "ingress_issue388.yaml", "Ingress targets Service", scorecard.GradeAllOK)
}
