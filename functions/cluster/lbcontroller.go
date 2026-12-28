package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// lbController is the AWS Load Balancer Controller in the EKS cluster. It is
// installed with the kubeconfig that the EKS writes, so it waits for the EKS.
type lbController struct{ noValidate }

func (lbController) Build(in *input) (built, error) {
	if !in.createAfter(keyLBController, keyEKS) {
		return built{messages: []string{waitsFor(keyLBController, keyEKS)}}, nil
	}

	parameters := &platformawsv1alpha1.AWSLBControllerSpecParameters{
		Region:             ptr.To(in.region),
		ManagementPolicies: policies[platformawsv1alpha1.AWSLBControllerSpecParametersManagementPoliciesItem](in.parameters),
		ProviderConfigName: ptr.To(in.providerConfigName),
		Helm:               &platformawsv1alpha1.AWSLBControllerSpecParametersHelm{ProviderConfigName: ptr.To(in.id)},
		ClusterNameSelector: &platformawsv1alpha1.AWSLBControllerSpecParametersClusterNameSelector{
			MatchLabels: &map[string]string{compositeLabel: in.topmostXR},
		},
	}
	// Without the VPC's ID the controller asks the EC2 metadata service for it.
	if in.vpcID != "" {
		parameters.VpcID = ptr.To(in.vpcID)
	}

	resources, err := toComposedResources(map[resource.Name]any{
		keyLBController: &platformawsv1alpha1.AWSLBController{
			APIVersion: ptr.To(platformawsv1alpha1.AWSLBControllerAPIVersionawsPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformawsv1alpha1.AWSLBControllerKindAWSLBController),
			Metadata:   in.metadata("lb-controller"),
			Spec:       &platformawsv1alpha1.AWSLBControllerSpec{Parameters: parameters},
		},
	})
	return built{resources: resources}, err
}
