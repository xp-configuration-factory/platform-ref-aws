package main

import (
	"fmt"

	"github.com/crossplane/function-sdk-go/errors"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
	"github.com/crossplane/function-sdk-go/resource"

	clusterv1alpha1 "dev.upbound.io/models/io/upbound/platformref/aws/v1alpha1"
)

// input is everything a run needs, read once from the request and never
// changed.
type input struct {
	*parameters

	// topmostXR is the name that Crossplane labels everything with that this XR
	// composes, down to the EKS cluster in AWS.
	topmostXR string

	exists map[resource.Name]bool // the observed resources
	ready  map[resource.Name]bool // those whose Ready condition is True

	// What the EKS and the Network report. Empty until they report a value.
	clusterName   string
	oidcIssuerURL string
	vpcID         string
	subnetIDs     []any
}

func newInput(req *fnv1.RunFunctionRequest) (*input, error) {
	oxr, err := request.GetObservedCompositeResource(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composite resource")
	}
	var xr clusterv1alpha1.Cluster
	if err := convertViaJSON(&xr, oxr.Resource); err != nil {
		return nil, errors.Wrap(err, "cannot convert composite resource")
	}
	p, err := parseParameters(&xr)
	if err != nil {
		return nil, err
	}
	observed, err := request.GetObservedComposedResources(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composed resources")
	}

	in := &input{
		parameters:    p,
		topmostXR:     oxr.Resource.GetLabels()[compositeLabel],
		exists:        map[resource.Name]bool{},
		ready:         map[resource.Name]bool{},
		clusterName:   observedString(observed, keyEKS, "status.eks.clusterName"),
		oidcIssuerURL: observedString(observed, keyEKS, "status.eks.oidcIssuerUrl"),
		vpcID:         observedString(observed, keyNetwork, "status.vpcId"),
	}
	// An XR that nothing composes gets its own name as the label, but a render
	// has no label.
	if in.topmostXR == "" {
		in.topmostXR = oxr.Resource.GetName()
	}
	for name, o := range observed {
		in.exists[name] = true
		in.ready[name] = o.Resource.GetCondition("Ready").Status == "True"
	}
	if o, ok := observed[keyNetwork]; ok {
		// A field that isn't there, or is null, leaves the list empty.
		_ = o.Resource.GetValueInto("status.subnetIds", &in.subnetIDs)
	}
	return in, nil
}

// observedString is empty when the resource or the field isn't there, or is
// null.
func observedString(observed map[resource.Name]resource.ObservedComposed, name resource.Name, path string) string {
	o, ok := observed[name]
	if !ok {
		return ""
	}
	s, _ := o.Resource.GetString(path)
	return s
}

// createAfter reports whether to compose a resource that is created only once
// another one is ready. Once it exists it stays: a resource missing from the
// desired state is deleted, whatever made the other one unready.
func (in *input) createAfter(name, other resource.Name) bool {
	return in.exists[name] || in.ready[other]
}

// waitsFor is the message of a closed gate: what the resource waits for.
func waitsFor(name, other resource.Name) string {
	return fmt.Sprintf("%s is composed once %s is ready", name, other)
}
