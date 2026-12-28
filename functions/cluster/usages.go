package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	protectionv1beta1 "dev.upbound.io/models/io/crossplane/protection/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
	gitopsv1alpha1 "dev.upbound.io/models/io/upbound/platform/gitops/v1alpha1"
	observev1alpha1 "dev.upbound.io/models/io/upbound/platform/observe/v1alpha1"
)

// usages order the deletion of the cluster: a resource stays until what uses it
// is gone. They are composed from the start and find both sides by selector.
type usages struct{ noValidate }

func (usages) Build(in *input) (built, error) {
	const (
		awsAPI     = string(platformawsv1alpha1.EKSApiVersionawsPlatformUpboundIoV1Alpha1)
		observeAPI = string(observev1alpha1.OssAPIVersionobservePlatformUpboundIoV1Alpha1)
		gitopsAPI  = string(gitopsv1alpha1.FluxAPIVersiongitopsPlatformUpboundIoV1Alpha1)
	)

	resources, err := toComposedResources(map[resource.Name]any{
		keyUsageNetworkByEKS:             usage(in, "network-by-eks", composedOf(awsAPI, "Network"), composedBy(awsAPI, "EKS")),
		keyUsageEKSByFlux:                usage(in, "eks-by-flux", composedOf(awsAPI, "EKS"), composedBy(gitopsAPI, "Flux")),
		keyUsageEKSByOss:                 usage(in, "eks-by-oss", composedOf(awsAPI, "EKS"), composedBy(observeAPI, "Oss")),
		in.keyUsageEKSByLabeledRelease(): usage(in, suffixEKSByLabeledRelease, composedOf(awsAPI, "EKS"), labeledRelease()),
		// A labeled app's Release must be uninstalled while the AWS Load Balancer
		// Controller still runs, or the load balancers and security groups it made
		// for the app's Ingress / Service leak and block VPC deletion. Guard on the
		// app's Release rather than its XR: an XR is gone as soon as it is deleted,
		// before its composed Release has finished uninstalling.
		in.keyUsageLBControllerByLabeledApp(): usage(in, suffixLBControllerByLabeledApp, composedOf(awsAPI, "AWSLBController"), labeledRelease()),
		in.keyUsageLBControllerByFlux():       usage(in, suffixLBControllerByFlux, composedOf(awsAPI, "AWSLBController"), composedBy(gitopsAPI, "Flux")),
	})
	if err != nil {
		return built{}, err
	}
	// The XR's readiness doesn't wait for these: a Usage isn't ready while its
	// selector finds nothing, and there may never be a labeled Release.
	for _, name := range []resource.Name{
		in.keyUsageEKSByLabeledRelease(), in.keyUsageLBControllerByLabeledApp(), in.keyUsageLBControllerByFlux(),
	} {
		resources[name].Ready = resource.ReadyTrue
	}
	return built{resources: resources}, nil
}

func usage(in *input, suffix string, of *protectionv1beta1.UsageSpecOf, by *protectionv1beta1.UsageSpecBy) *protectionv1beta1.Usage {
	return &protectionv1beta1.Usage{
		APIVersion: ptr.To(protectionv1beta1.UsageAPIVersionprotectionCrossplaneIoV1Beta1),
		Kind:       ptr.To(protectionv1beta1.UsageKindUsage),
		Metadata:   in.metadata(suffix),
		Spec:       &protectionv1beta1.UsageSpec{ReplayDeletion: ptr.To(true), Of: of, By: by},
	}
}

// composedOf selects the resource of a kind that this XR composes.
func composedOf(apiVersion, kind string) *protectionv1beta1.UsageSpecOf {
	return &protectionv1beta1.UsageSpecOf{
		APIVersion:       ptr.To(apiVersion),
		Kind:             ptr.To(kind),
		ResourceSelector: &protectionv1beta1.UsageSpecOfResourceSelector{MatchControllerRef: ptr.To(true)},
	}
}

// composedBy selects the resource of a kind that this XR composes.
func composedBy(apiVersion, kind string) *protectionv1beta1.UsageSpecBy {
	return &protectionv1beta1.UsageSpecBy{
		APIVersion:       ptr.To(apiVersion),
		Kind:             ptr.To(kind),
		ResourceSelector: &protectionv1beta1.UsageSpecByResourceSelector{MatchControllerRef: ptr.To(true)},
	}
}

// labeledRelease selects a Helm Release in the XR's namespace that has the
// deletion-ordering label.
func labeledRelease() *protectionv1beta1.UsageSpecBy {
	return &protectionv1beta1.UsageSpecBy{
		APIVersion: ptr.To("helm.m.crossplane.io/v1beta1"),
		Kind:       ptr.To("Release"),
		ResourceSelector: &protectionv1beta1.UsageSpecByResourceSelector{
			MatchLabels: &map[string]string{deletionOrderingLabel: deletionOrderingOn},
		},
	}
}
