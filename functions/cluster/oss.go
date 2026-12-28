package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	observev1alpha1 "dev.upbound.io/models/io/upbound/platform/observe/v1alpha1"
)

// oss is Prometheus and Grafana. The load balancer controller's webhook refuses
// what is installed while it starts, so they wait for the controller.
type oss struct{ noValidate }

func (oss) Build(in *input) (built, error) {
	if !in.createAfter(keyOss, keyLBController) {
		return built{messages: []string{waitsFor(keyOss, keyLBController)}}, nil
	}

	operators := &observev1alpha1.OssSpecParametersOperators{}
	if o := in.operators.Prometheus; o != nil {
		operators.Prometheus = &observev1alpha1.OssSpecParametersOperatorsPrometheus{Version: o.Version}
	}

	resources, err := toComposedResources(map[resource.Name]any{
		keyOss: &observev1alpha1.Oss{
			APIVersion: ptr.To(observev1alpha1.OssAPIVersionobservePlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(observev1alpha1.OssKindOss),
			Metadata:   in.metadata("oss"),
			Spec: &observev1alpha1.OssSpec{Parameters: &observev1alpha1.OssSpecParameters{
				ID:                 ptr.To(in.id),
				ManagementPolicies: policies[observev1alpha1.OssSpecParametersManagementPoliciesItem](in.parameters),
				Operators:          operators,
			}},
		},
	})
	return built{resources: resources}, err
}
