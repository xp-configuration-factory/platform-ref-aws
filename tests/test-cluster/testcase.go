package main

import (
	"k8s.io/utils/ptr"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

// A testCase renders one Cluster next to the observed resources.
type testCase struct {
	name string

	// The Cluster is either the file at xrPath or xr.
	xrPath string
	xr     object

	observed []object
	expected []object
}

func (c testCase) build() metav1alpha1.CompositionTest {
	test := metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(c.name)},
		Spec: &metav1alpha1.CompositionTestSpec{
			CompositionPath: ptr.To("apis/clusters/composition.yaml"),
			XrdPath:         ptr.To("apis/clusters/definition.yaml"),
			AssertResources: &c.expected,
			TimeoutSeconds:  ptr.To(120),
			Validate:        ptr.To(false),
		},
	}
	if len(c.observed) > 0 {
		test.Spec.ObservedResources = &c.observed
	}
	if c.xrPath != "" {
		test.Spec.XrPath = ptr.To(c.xrPath)
	} else {
		test.Spec.Xr = &c.xr
	}
	return test
}

// clusterXR is a Cluster with the parameters that the XRD requires and those given. Its name is its id.
func clusterXR(id string, parameters object) object {
	return object{
		"apiVersion": clusterAPIVersion,
		"kind":       "Cluster",
		"metadata": object{
			"name":      id,
			"namespace": "default",
			"labels":    object{deletionOrderingLabel: "enabled"},
		},
		"spec": object{"parameters": merge(object{
			"id":     id,
			"region": "us-west-2",
			"nodes":  object{"count": 3},
			"gitops": object{"git": object{
				"url": "https://example.com/git/repo",
				"ref": object{"name": "refs/heads/main"},
			}},
		}, parameters)},
	}
}

// observed is the expected resource as the cluster has it, in the namespace default. A render takes a resource as observed
// only with the name, the namespace and the composition resource name.
func observed(resource, status object) object {
	metadata := resource["metadata"].(object)
	return object{
		"apiVersion": resource["apiVersion"],
		"kind":       resource["kind"],
		"metadata": object{
			"name":      metadata["name"],
			"namespace": "default",
			"annotations": object{
				resourceNameAnnotation: metadata["annotations"].(object)[resourceNameAnnotation],
			},
		},
		"status": status,
	}
}

func ready() object    { return object{"conditions": conditions("True")} }
func notReady() object { return object{"conditions": conditions("False")} }

func conditions(ready string) []object {
	condition := func(conditionType, status, reason string) object {
		return object{
			"type":               conditionType,
			"status":             status,
			"reason":             reason,
			"lastTransitionTime": "2025-08-13T22:30:00Z",
		}
	}
	return []object{condition("Synced", "True", "ReconcileSuccess"), condition("Ready", ready, "Test")}
}
