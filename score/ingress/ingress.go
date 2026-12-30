package ingress

import (
	"fmt"

	networkingv1 "k8s.io/api/networking/v1"

	ks "github.com/zegl/kube-score/domain"
	"github.com/zegl/kube-score/score/checks"
	"github.com/zegl/kube-score/scorecard"
)

func Register(allChecks *checks.Checks, services ks.Services) {
	allChecks.RegisterIngressCheck("Ingress targets Service", `Makes sure that the Ingress targets a Service`, ingressTargetsService(services.Services()))
}

func ingressTargetsService(allServices []ks.Service) func(ks.Ingress) (scorecard.TestScore, error) {
	return func(ingress ks.Ingress) (scorecard.TestScore, error) {
		return ingressTargetsServiceCommon(ingress, allServices)
	}
}

func ingressTargetsServiceCommon(ingress ks.Ingress, allServices []ks.Service) (score scorecard.TestScore, err error) {
	allRulesHaveMatches := true

	for _, rule := range rulesWithDefaultBackend(ingress) {
		if rule.IngressRuleValue.HTTP == nil {
			continue
		}

		for _, path := range rule.IngressRuleValue.HTTP.Paths {

			pathHasMatch := false

			for _, srv := range allServices {
				service := srv.Service()

				if service.Namespace != ingress.GetObjectMeta().Namespace {
					continue
				}
				if path.Backend.Service == nil {
					continue
				}

				if service.Name == path.Backend.Service.Name {
					for _, servicePort := range service.Spec.Ports {
						if path.Backend.Service.Port.Number > 0 && servicePort.Port == path.Backend.Service.Port.Number {
							pathHasMatch = true
						} else if servicePort.Name == path.Backend.Service.Port.Name {
							pathHasMatch = true
						}
					}
				}
			}

			if !pathHasMatch {
				allRulesHaveMatches = false
				if path.Backend.Service != nil {
					if path.Backend.Service.Port.Number > 0 {
						score.AddComment(path.Path, "No service match was found", fmt.Sprintf("No service with name %s and port number %d was found", path.Backend.Service.Name, path.Backend.Service.Port.Number))
					} else {
						score.AddComment(path.Path, "No service match was found", fmt.Sprintf("No service with name %s and port named %s was found", path.Backend.Service.Name, path.Backend.Service.Port.Name))
					}
				} else {
					score.AddComment(path.Path, "No service match was found", "")
				}
			}
		}
	}

	if allRulesHaveMatches {
		score.Grade = scorecard.GradeAllOK
	} else {
		score.Grade = scorecard.GradeCritical
	}

	return
}

// rulesWithDefaultBackend returns the rules of the Ingress. A default backend that is a Service is
// added as a rule of its own, so that it's checked in the same way as the other backends.
func rulesWithDefaultBackend(ingress ks.Ingress) []networkingv1.IngressRule {
	backend := ingress.DefaultBackend()
	if backend == nil || backend.Service == nil {
		return ingress.Rules()
	}

	defaultRule := networkingv1.IngressRule{
		IngressRuleValue: networkingv1.IngressRuleValue{
			HTTP: &networkingv1.HTTPIngressRuleValue{
				Paths: []networkingv1.HTTPIngressPath{{Path: "defaultBackend", Backend: *backend}},
			},
		},
	}
	return append([]networkingv1.IngressRule{defaultRule}, ingress.Rules()...)
}
