package score

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zegl/kube-score/config"
	ks "github.com/zegl/kube-score/domain"

	"github.com/zegl/kube-score/scorecard"
)

func TestHorizontalPodAutoscalerV1TargetsDeployment(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-autoscalingv1-targets-deployment.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeAllOK)
}

func TestHorizontalPodAutoscalerV2TargetsDeployment(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-autoscalingv2-targets-deployment.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeAllOK)
}

func TestHorizontalPodAutoscalerV2beta1TargetsDeployment(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-autoscalingv2beta1-targets-deployment.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeAllOK)
}

func TestHorizontalPodAutoscalerV2beta2TargetsDeployment(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-autoscalingv2beta2-targets-deployment.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeAllOK)
}

func TestHorizontalPodAutoscalerV2TargetsUnknownCRD(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-targets-argo-rollout.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeAllOK)
}

func TestHorizontalPodAutoscalerV2TargetsUnknownCRDOtherNamespace(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-targets-argo-rollout-other-namespace.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeCritical)
}

func TestUnparsedKindsProduceNoScorecard(t *testing.T) {
	t.Parallel()
	sc, err := testScore([]ks.NamedReader{testFile("unparsed-kinds.yaml")}, nil, &config.RunConfiguration{
		KubernetesVersion: config.Semver{Major: 1, Minor: 18},
	})
	assert.NoError(t, err)
	assert.Empty(t, sc)
}

func TestUnknownKindIsNotScored(t *testing.T) {
	t.Parallel()
	sc, err := testScore([]ks.NamedReader{testFile("hpa-targets-argo-rollout.yaml")}, nil, &config.RunConfiguration{
		KubernetesVersion: config.Semver{Major: 1, Minor: 18},
	})
	assert.NoError(t, err)
	for _, o := range sc {
		assert.NotEqual(t, "Rollout", o.TypeMeta.Kind)
	}
}

func TestHorizontalPodAutoscalerHasNoTarget(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-has-no-target.yaml", "HorizontalPodAutoscaler has target", scorecard.GradeCritical)
}

func TestHorizontalPodAutoscalerMinReplicasOk(t *testing.T) {
	t.Parallel()
	testExpectedScore(t, "hpa-min-replicas-ok.yaml", "HorizontalPodAutoscaler Replicas", scorecard.GradeAllOK)
}

func TestHorizontalPodAutoscalerMinReplicasNok(t *testing.T) {
	t.Parallel()
	testExpectedScoreWithConfig(t, []ks.NamedReader{testFile("hpa-min-replicas-nok.yaml")}, nil, &config.RunConfiguration{
		MinReplicasHPA: 2,
	}, "HorizontalPodAutoscaler Replicas", scorecard.GradeWarning)
}

func TestHorizontalPodAutoscalerMinReplicasMin5ReplicasNotOk(t *testing.T) {
	t.Parallel()
	testExpectedScoreWithConfig(t, []ks.NamedReader{testFile("hpa-min-replicas-nok.yaml")}, nil, &config.RunConfiguration{
		MinReplicasHPA: 5,
	}, "HorizontalPodAutoscaler Replicas", scorecard.GradeWarning)
}

func TestHorizontalPodAutoscalerMinReplicasMin1ReplicaOk(t *testing.T) {
	t.Parallel()
	testExpectedScoreWithConfig(t, []ks.NamedReader{testFile("hpa-min-replicas-nok.yaml")}, nil, &config.RunConfiguration{
		MinReplicasHPA: 1,
	}, "HorizontalPodAutoscaler Replicas", scorecard.GradeAllOK)
}
