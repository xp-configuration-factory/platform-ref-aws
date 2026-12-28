package main

import (
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"

	gitopsv1alpha1 "dev.upbound.io/models/io/upbound/platform/gitops/v1alpha1"
)

// flux is Flux and the Git repository it syncs to the cluster. The load balancer
// controller's webhook refuses what is installed while it starts, so Flux waits
// for the controller.
type flux struct{ noValidate }

func (flux) Build(in *input) (built, error) {
	if !in.createAfter(keyFlux, keyLBController) {
		return built{messages: []string{waitsFor(keyFlux, keyLBController)}}, nil
	}
	// Not in Validate: a Cluster without a repository is composed until its Flux
	// is due.
	source, err := gitSource(in)
	if err != nil {
		return built{}, err
	}

	operators := &gitopsv1alpha1.FluxSpecParametersOperators{}
	if o := in.operators.Flux; o != nil {
		operators.Flux = &gitopsv1alpha1.FluxSpecParametersOperatorsFlux{Version: ptr.To(ptr.Deref(o.Version, defaultFluxVersion))}
	}
	if o := in.operators.FluxSync; o != nil {
		operators.FluxSync = &gitopsv1alpha1.FluxSpecParametersOperatorsFluxSync{Version: ptr.To(ptr.Deref(o.Version, defaultFluxSyncVersion))}
	}

	resources, err := toComposedResources(map[resource.Name]any{
		keyFlux: &gitopsv1alpha1.Flux{
			APIVersion: ptr.To(gitopsv1alpha1.FluxAPIVersiongitopsPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(gitopsv1alpha1.FluxKindFlux),
			Metadata:   in.metadata("flux"),
			Spec: &gitopsv1alpha1.FluxSpec{Parameters: &gitopsv1alpha1.FluxSpecParameters{
				ManagementPolicies: policies[gitopsv1alpha1.FluxSpecParametersManagementPoliciesItem](in.parameters),
				ProviderConfigName: ptr.To(in.id),
				Operators:          operators,
				Source:             source,
			}},
		},
	})
	return built{resources: resources}, err
}

func gitSource(in *input) (*gitopsv1alpha1.FluxSpecParametersSource, error) {
	git := in.git
	if git == nil {
		return nil, errors.New("required but not set: spec.parameters.gitops.git")
	}
	var missing []string
	if git.URL == nil {
		missing = append(missing, "spec.parameters.gitops.git.url")
	}
	if git.Ref == nil {
		missing = append(missing, "spec.parameters.gitops.git.ref")
	}
	if len(missing) > 0 {
		return nil, errors.Errorf("required but not set: %s", strings.Join(missing, ", "))
	}
	return &gitopsv1alpha1.FluxSpecParametersSource{Git: &gitopsv1alpha1.FluxSpecParametersSourceGit{
		URL:      git.URL,
		Ref:      &gitopsv1alpha1.FluxSpecParametersSourceGitRef{Name: git.Ref.Name},
		Path:     ptr.To(ptr.Deref(git.Path, defaultGitPath)),
		Interval: ptr.To(ptr.Deref(git.Interval, defaultGitInterval)),
		Timeout:  ptr.To(ptr.Deref(git.Timeout, defaultGitTimeout)),
	}}, nil
}
