package main

import (
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"

	clusterv1alpha1 "dev.upbound.io/models/io/upbound/platformref/aws/v1alpha1"
)

// The defaults of the composed XRs, for a value that the Cluster doesn't set. The
// EKS's Kubernetes version has none here: it is left out.
const (
	defaultProviderConfigName = "default"
	defaultInstanceType       = "t3.small"
	defaultFluxVersion        = "2.10.6"
	defaultFluxSyncVersion    = "1.7.2"
	defaultGitInterval        = "5m0s"
	defaultGitTimeout         = "60s"
	defaultGitPath            = "/"
)

// parameters are the XR's spec.parameters, defaulted.
type parameters struct {
	id                 string
	region             string
	version            *string
	providerConfigName string // of the AWS resources
	managementPolicies []string
	principalARN       *string // nil: the XR sets no iam

	nodeCount    int
	instanceType string

	// An operator is nil when the XR doesn't set it.
	operators clusterv1alpha1.ClusterSpecParametersOperators
	git       *clusterv1alpha1.ClusterSpecParametersGitopsGit
}

func parseParameters(xr *clusterv1alpha1.Cluster) (*parameters, error) {
	if xr.Spec == nil || xr.Spec.Parameters == nil {
		return nil, errors.New("required but not set: spec.parameters")
	}
	in := xr.Spec.Parameters
	nodes := ptr.Deref(in.Nodes, clusterv1alpha1.ClusterSpecParametersNodes{})
	var missing []string
	if in.ID == nil {
		missing = append(missing, "spec.parameters.id")
	}
	if in.Region == nil {
		missing = append(missing, "spec.parameters.region")
	}
	if nodes.Count == nil {
		missing = append(missing, "spec.parameters.nodes.count")
	}
	if len(missing) > 0 {
		return nil, errors.Errorf("required but not set: %s", strings.Join(missing, ", "))
	}

	p := &parameters{
		id:                 *in.ID,
		region:             *in.Region,
		providerConfigName: ptr.Deref(in.ProviderConfigName, ""),
		principalARN:       ptr.Deref(in.Iam, clusterv1alpha1.ClusterSpecParametersIam{}).PrincipalArn,
		nodeCount:          *nodes.Count,
		instanceType:       ptr.Deref(nodes.InstanceType, defaultInstanceType),
		operators:          ptr.Deref(in.Operators, clusterv1alpha1.ClusterSpecParametersOperators{}),
		git:                ptr.Deref(in.Gitops, clusterv1alpha1.ClusterSpecParametersGitops{}).Git,
	}
	if in.Version != nil {
		p.version = ptr.To(string(*in.Version))
	}
	if p.providerConfigName == "" {
		p.providerConfigName = defaultProviderConfigName
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	return p, nil
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}
