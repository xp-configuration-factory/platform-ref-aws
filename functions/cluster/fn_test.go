package main

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

// The composition tests cover what each parameter and each observed state
// renders. These cover what they can't reach: an XR without the XRD's defaults,
// fatal results, messages, and what earlier pipeline steps desire. The gates are
// tested in both.

// immediate are composed from the start.
var immediate = []string{
	"Network", "EKS",
	"usageXNetworkByEKS", "usageXEksByFlux", "usageXEksByOss",
	"shop-eks-by-labeled-release", "shop-lb-controller-by-labeled-app", "shop-lb-controller-by-flux",
}

// gated wait for another resource before they are created.
var gated = []string{"AWSLBController", "Oss", "Flux"}

func mustResource(t *testing.T, v any) *fnv1.Resource {
	t.Helper()
	bs, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}
}

// bareParameters are those the XRD requires. The XRD would default others.
func bareParameters() map[string]any {
	return map[string]any{
		"id":     "shop",
		"region": "eu-central-1",
		"nodes":  map[string]any{"count": 3},
		"gitops": map[string]any{"git": map[string]any{"url": "https://example.com/r", "ref": map[string]any{}}},
	}
}

func xr(t *testing.T, spec map[string]any) *fnv1.Resource {
	t.Helper()
	return mustResource(t, map[string]any{
		"apiVersion": "aws.platformref.upbound.io/v1alpha1",
		"kind":       "Cluster",
		"metadata":   map[string]any{"name": "payments", "namespace": "team-a"},
		"spec":       spec,
	})
}

func bareXR(t *testing.T) *fnv1.Resource {
	t.Helper()
	return xr(t, map[string]any{"parameters": bareParameters()})
}

// observed are composed resources by name, with the status of their Ready
// condition.
func observed(t *testing.T, ready map[string]string) map[string]*fnv1.Resource {
	t.Helper()
	out := map[string]*fnv1.Resource{}
	for name, status := range ready {
		out[name] = mustResource(t, map[string]any{"status": map[string]any{"conditions": []any{
			map[string]any{"type": "Synced", "status": "True"},
			map[string]any{"type": "Ready", "status": status},
		}}})
	}
	return out
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func messages(rsp *fnv1.RunFunctionResponse, severity fnv1.Severity) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		if r.GetSeverity() == severity {
			msgs = append(msgs, r.GetMessage())
		}
	}
	return msgs
}

func fatals(rsp *fnv1.RunFunctionResponse) []string {
	return messages(rsp, fnv1.Severity_SEVERITY_FATAL)
}

func composedNames(rsp *fnv1.RunFunctionResponse) []string {
	return slices.Sorted(maps.Keys(rsp.GetDesired().GetResources()))
}

func with(names []string, more ...string) []string {
	return slices.Sorted(slices.Values(slices.Concat(names, more)))
}

func TestCreationOrder(t *testing.T) {
	const (
		controllerWaits = "AWSLBController is composed once EKS is ready"
		ossWaits        = "Oss is composed once AWSLBController is ready"
		fluxWaits       = "Flux is composed once AWSLBController is ready"
	)
	cases := map[string]struct {
		observed map[string]string
		want     []string
		messages []string
	}{
		"Nothing":            {nil, nil, []string{controllerWaits, ossWaits, fluxWaits}},
		"EKSUnready":         {map[string]string{"EKS": "False"}, nil, []string{controllerWaits, ossWaits, fluxWaits}},
		"EKSReady":           {map[string]string{"EKS": "True"}, []string{"AWSLBController"}, []string{ossWaits, fluxWaits}},
		"ControllerUnready":  {map[string]string{"EKS": "True", "AWSLBController": "False"}, []string{"AWSLBController"}, []string{ossWaits, fluxWaits}},
		"ControllerReady":    {map[string]string{"EKS": "True", "AWSLBController": "True"}, gated, nil},
		"NetworkReadyIsNone": {map[string]string{"Network": "True"}, nil, []string{controllerWaits, ossWaits, fluxWaits}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: bareXR(t), Resources: observed(t, tc.observed)}})
			if f := fatals(rsp); len(f) != 0 {
				t.Fatalf("fatal results: %q", f)
			}
			if diff := cmp.Diff(with(immediate, tc.want...), composedNames(rsp)); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.messages, messages(rsp, fnv1.Severity_SEVERITY_NORMAL)); diff != "" {
				t.Errorf("messages (-want +got):\n%s", diff)
			}
		})
	}
}

// Closing a gate keeps what exists behind it: Crossplane deletes a resource that
// is missing from the desired state.
func TestClosedGatesKeepWhatExists(t *testing.T) {
	cases := map[string]struct {
		observed map[string]string
		want     []string
	}{
		"AWSLBController": {map[string]string{"EKS": "False", "AWSLBController": "True", "Oss": "True", "Flux": "True"}, gated},
		"Oss":             {map[string]string{"EKS": "True", "AWSLBController": "False", "Oss": "True"}, []string{"AWSLBController", "Oss"}},
		"Flux":            {map[string]string{"EKS": "True", "AWSLBController": "False", "Flux": "True"}, []string{"AWSLBController", "Flux"}},
		"All":             {map[string]string{"EKS": "False", "AWSLBController": "False", "Oss": "False", "Flux": "False"}, gated},
		// The EKS and the AWSLBController are gone altogether.
		"NothingInFrontOfThem": {map[string]string{"Oss": "Unknown", "Flux": "Unknown"}, []string{"Oss", "Flux"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: bareXR(t), Resources: observed(t, tc.observed)}})
			if f := fatals(rsp); len(f) != 0 {
				t.Fatalf("fatal results: %q", f)
			}
			if diff := cmp.Diff(with(immediate, tc.want...), composedNames(rsp)); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
		})
	}
}

// Without the XRD's defaults the function fills in those of the composed XRs. The
// version, and an operator that the XR doesn't set, are left out.
func TestDefaults(t *testing.T) {
	parameters := func(t *testing.T, operators map[string]any) map[string]any {
		t.Helper()
		p := bareParameters()
		if operators != nil {
			p["operators"] = operators
		}
		rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{
			Composite: xr(t, map[string]any{"parameters": p}),
			Resources: observed(t, map[string]string{"EKS": "True", "AWSLBController": "True"}),
		}})
		if f := fatals(rsp); len(f) != 0 {
			t.Fatalf("fatal results: %q", f)
		}
		got := map[string]any{}
		for _, name := range []string{"EKS", "AWSLBController", "Oss", "Flux"} {
			got[name] = rsp.GetDesired().GetResources()[name].GetResource().AsMap()["spec"].(map[string]any)["parameters"]
		}
		return got
	}
	want := func(ossOperators, fluxOperators map[string]any) map[string]any {
		all := []any{"*"}
		return map[string]any{
			"EKS": map[string]any{
				"id": "shop", "region": "eu-central-1", "naming": "Generated",
				"managementPolicies": all, "providerConfigName": "default",
				"nodes": map[string]any{"count": float64(3), "instanceType": "t3.small"},
			},
			"AWSLBController": map[string]any{
				"region": "eu-central-1", "managementPolicies": all, "providerConfigName": "default",
				"helm":                map[string]any{"providerConfigName": "shop"},
				"clusterNameSelector": map[string]any{"matchLabels": map[string]any{"crossplane.io/composite": "payments"}},
			},
			"Oss": map[string]any{"id": "shop", "managementPolicies": all, "operators": ossOperators},
			"Flux": map[string]any{
				"managementPolicies": all, "providerConfigName": "shop", "operators": fluxOperators,
				"source": map[string]any{"git": map[string]any{
					"url": "https://example.com/r", "ref": map[string]any{}, "path": "/", "interval": "5m0s", "timeout": "60s",
				}},
			},
		}
	}

	t.Run("NoOperators", func(t *testing.T) {
		if diff := cmp.Diff(want(map[string]any{}, map[string]any{}), parameters(t, nil)); diff != "" {
			t.Errorf("parameters (-want +got):\n%s", diff)
		}
	})
	t.Run("OperatorsWithoutVersion", func(t *testing.T) {
		got := parameters(t, map[string]any{"prometheus": map[string]any{}, "flux": map[string]any{}, "fluxSync": map[string]any{}})
		if diff := cmp.Diff(want(
			map[string]any{"prometheus": map[string]any{}},
			map[string]any{"flux": map[string]any{"version": "2.10.6"}, "fluxSync": map[string]any{"version": "1.7.2"}},
		), got); diff != "" {
			t.Errorf("parameters (-want +got):\n%s", diff)
		}
	})
}

// Nothing is composed from an incomplete XR, and what earlier steps desire stays
// as it was.
func TestMissingParameters(t *testing.T) {
	without := func(name string) map[string]any {
		p := bareParameters()
		delete(p, name)
		return map[string]any{"parameters": p}
	}
	gitops := func(v map[string]any) map[string]any {
		p := bareParameters()
		p["gitops"] = v
		return map[string]any{"parameters": p}
	}
	noCount := without("nodes")
	noCount["parameters"].(map[string]any)["nodes"] = map[string]any{"instanceType": "m5.large"}

	controllerReady := map[string]string{"EKS": "True", "AWSLBController": "True"}
	cases := map[string]struct {
		spec     map[string]any
		observed map[string]string
		want     string
	}{
		"Parameters": {map[string]any{}, nil, "required but not set: spec.parameters"},
		"Everything": {
			map[string]any{"parameters": map[string]any{}}, nil,
			"required but not set: spec.parameters.id, spec.parameters.region, spec.parameters.nodes.count",
		},
		"ID":     {without("id"), nil, "required but not set: spec.parameters.id"},
		"Region": {without("region"), nil, "required but not set: spec.parameters.region"},
		"Nodes":  {without("nodes"), nil, "required but not set: spec.parameters.nodes.count"},
		"Count":  {noCount, nil, "required but not set: spec.parameters.nodes.count"},
		// Only the Flux needs these, so they are missed once it is composed.
		"Gitops": {without("gitops"), controllerReady, "required but not set: spec.parameters.gitops.git"},
		"GitopsOfExistingFlux": {
			without("gitops"), map[string]string{"Flux": "True"},
			"required but not set: spec.parameters.gitops.git",
		},
		"Git": {gitops(map[string]any{}), controllerReady, "required but not set: spec.parameters.gitops.git"},
		"URLAndRef": {
			gitops(map[string]any{"git": map[string]any{}}), controllerReady,
			"required but not set: spec.parameters.gitops.git.url, spec.parameters.gitops.git.ref",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			earlier := &fnv1.State{Resources: map[string]*fnv1.Resource{
				"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"}),
			}}
			rsp := run(t, &fnv1.RunFunctionRequest{
				Observed: &fnv1.State{Composite: xr(t, tc.spec), Resources: observed(t, tc.observed)},
				Desired:  earlier,
			})
			if diff := cmp.Diff([]string{tc.want}, fatals(rsp)); diff != "" {
				t.Errorf("fatal results (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(earlier, rsp.GetDesired(), protocmp.Transform()); diff != "" {
				t.Errorf("desired state (-want +got):\n%s", diff)
			}
		})
	}
	t.Run("GitopsBeforeTheFluxIsDue", func(t *testing.T) {
		rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{
			Composite: xr(t, without("gitops")),
			Resources: observed(t, map[string]string{"EKS": "True"}),
		}})
		if f := fatals(rsp); len(f) != 0 {
			t.Errorf("fatal results: want none, got %q", f)
		}
		if diff := cmp.Diff(with(immediate, "AWSLBController"), composedNames(rsp)); diff != "" {
			t.Errorf("composed resources (-want +got):\n%s", diff)
		}
	})
}

// What earlier pipeline steps desire is added to, never replaced.
func TestEarlierStepsAreKept(t *testing.T) {
	rsp := run(t, &fnv1.RunFunctionRequest{
		Observed: &fnv1.State{
			Composite: bareXR(t),
			Resources: map[string]*fnv1.Resource{
				"EKS":     mustResource(t, map[string]any{"status": map[string]any{"eks": map[string]any{"clusterName": "shop-1a2b"}}}),
				"Network": mustResource(t, map[string]any{"status": map[string]any{"subnetIds": []any{"subnet-0a", "subnet-0b"}}}),
			},
		},
		Desired: &fnv1.State{
			Composite: mustResource(t, map[string]any{"status": map[string]any{"earlier": "kept"}}),
			Resources: map[string]*fnv1.Resource{"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"})},
		},
	})
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	if diff := cmp.Diff(with(immediate, "earlier"), composedNames(rsp)); diff != "" {
		t.Errorf("composed resources (-want +got):\n%s", diff)
	}
	want := map[string]any{"earlier": "kept", "clusterName": "shop-1a2b", "subnetIds": []any{"subnet-0a", "subnet-0b"}}
	if diff := cmp.Diff(want, rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]); diff != "" {
		t.Errorf("status (-want +got):\n%s", diff)
	}
}

func TestSameResourceTwiceIsAnError(t *testing.T) {
	_, err := compose(&input{parameters: &parameters{}}, []component{network{}, network{}}, nil)
	want := "more than one component builds the resource Network"
	if err == nil || err.Error() != want {
		t.Errorf("error: want %q, got %v", want, err)
	}
}
