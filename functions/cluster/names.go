package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
)

// The composition resource names. Renaming one deletes the live resource and
// creates another.
const (
	keyNetwork      resource.Name = "Network"
	keyEKS          resource.Name = "EKS"
	keyLBController resource.Name = "AWSLBController"
	keyOss          resource.Name = "Oss"
	keyFlux         resource.Name = "Flux"

	keyUsageNetworkByEKS resource.Name = "usageXNetworkByEKS"
	keyUsageEKSByFlux    resource.Name = "usageXEksByFlux"
	keyUsageEKSByOss     resource.Name = "usageXEksByOss"
)

const (
	externalNameAnnotation = "crossplane.io/external-name"

	// compositeLabel is on everything an XR composes, at any depth. Its value is
	// the name of the topmost XR.
	compositeLabel = "crossplane.io/composite"

	// deletionOrderingLabel marks what a Usage selects by label.
	deletionOrderingLabel = "platform.upbound.io/deletion-ordering"
	deletionOrderingOn    = "enabled"
)

// The Usages whose composition resource name is their own metadata.name.
const (
	suffixEKSByLabeledRelease      = "eks-by-labeled-release"
	suffixLBControllerByLabeledApp = "lb-controller-by-labeled-app"
	suffixLBControllerByFlux       = "lb-controller-by-flux"
)

func (p *parameters) keyUsageEKSByLabeledRelease() resource.Name {
	return resource.Name(p.name(suffixEKSByLabeledRelease))
}

func (p *parameters) keyUsageLBControllerByLabeledApp() resource.Name {
	return resource.Name(p.name(suffixLBControllerByLabeledApp))
}

func (p *parameters) keyUsageLBControllerByFlux() resource.Name {
	return resource.Name(p.name(suffixLBControllerByFlux))
}

// name is the metadata.name of a composed resource: every one is named after
// spec.parameters.id.
func (p *parameters) name(suffix string) string { return p.id + "-" + suffix }

func (p *parameters) metadata(suffix string) *metav1.ObjectMeta {
	return &metav1.ObjectMeta{Name: ptr.To(p.name(suffix))}
}
