package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// eks is the EKS cluster with its nodes.
type eks struct{ noValidate }

func (eks) Build(in *input) (built, error) {
	metadata := in.metadata("eks")
	metadata.Annotations = &map[string]string{externalNameAnnotation: in.id}
	// The AWSLBController composes a Usage that finds the EKS only by this label,
	// and isn't ready while it finds none. So the EKS always has it, whatever the
	// labels of the XR.
	metadata.Labels = &map[string]string{deletionOrderingLabel: deletionOrderingOn}

	parameters := &platformawsv1alpha1.EKSSpecParameters{
		ID:                 ptr.To(in.id),
		Region:             ptr.To(in.region),
		Naming:             ptr.To(platformawsv1alpha1.EKSSpecParametersNamingGenerated),
		ManagementPolicies: policies[platformawsv1alpha1.EKSSpecParametersManagementPoliciesItem](in.parameters),
		ProviderConfigName: ptr.To(in.providerConfigName),
		Nodes: &platformawsv1alpha1.EKSSpecParametersNodes{
			Count:        ptr.To(in.nodeCount),
			InstanceType: ptr.To(in.instanceType),
		},
	}
	if in.version != nil {
		parameters.Version = ptr.To(platformawsv1alpha1.EKSSpecParametersVersion(*in.version))
	}
	if in.principalARN != nil {
		parameters.Iam = &platformawsv1alpha1.EKSSpecParametersIam{PrincipalArn: in.principalARN}
	}

	resources, err := toComposedResources(map[resource.Name]any{
		keyEKS: &platformawsv1alpha1.EKS{
			APIVersion: ptr.To(platformawsv1alpha1.EKSApiVersionawsPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformawsv1alpha1.EKSKindEKS),
			Metadata:   metadata,
			Spec:       &platformawsv1alpha1.EKSSpec{Parameters: parameters},
		},
	})
	return built{resources: resources}, err
}
