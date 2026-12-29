// Package main generates the composition tests of Cluster.
//
// They pin the identity, the name and the spec of the resources the function composes, when it composes them, and the status
// it writes on the Cluster. A field nobody expects fails them too.
package main

import (
	"fmt"
	"os"
	"slices"

	"sigs.k8s.io/yaml"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

func main() {
	cases := slices.Concat(
		[]testCase{example()},
		gateCases(),
		readinessCases(),
		vpcIDCases(),
		[]testCase{everyParameter()},
		nameCases(),
		edgeCases(),
		labelCases(),
		regionCases(),
		statusCases(),
	)
	tests := make([]metav1alpha1.CompositionTest, 0, len(cases))
	for _, c := range cases {
		tests = append(tests, c.build())
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// example renders the shipped example with everything composed. The Cluster has the XRD's defaults.
func example() testCase {
	const (
		id     = "platform-ref-aws"
		region = "us-west-2"
		url    = "https://github.com/upbound/platform-ref-aws/"
		path   = "./tests/fixtures/flux-sync"
	)
	xr := cluster(id, id, "AWSLBController", "Flux", "Oss")
	xr["spec"].(object)["parameters"] = object{
		"id":                 id,
		"region":             region,
		"version":            "1.32",
		"managementPolicies": []string{"*"},
		"providerConfigName": "default",
		"nodes":              object{"count": 3, "instanceType": "t3.small"},
		"operators": object{
			"flux":       object{"version": "2.10.6"},
			"fluxSync":   object{"version": "1.7.2"},
			"prometheus": object{"version": "52.1.0"},
		},
		"gitops": object{"git": object{
			"interval": "5m0s",
			"timeout":  "60s",
			"url":      url,
			"path":     path,
			"ref":      object{"name": "refs/heads/main"},
		}},
	}
	controller := lbController(id, merge(defaultCommon(region), object{
		"clusterNameSelector": clusterNameSelector(id),
		"vpcId":               "vpc-test123",
	}))
	source := defaultSource(url, object{"name": "refs/heads/main"})
	source["git"].(object)["path"] = path
	gitops := flux(id, object{
		"managementPolicies": []string{"*"},
		"operators":          defaultFluxOperators(),
		"source":             source,
	})
	return testCase{
		name:   "test-cluster",
		xrPath: "examples/cluster-xr.yaml",
		observed: []object{
			observed(defaultNetwork(id, region), object{"vpcId": "vpc-test123"}),
			observed(gitops, ready()),
			observed(defaultEKS(id, region), merge(ready(), object{"eks": object{"clusterName": "platform-ref-aws-cluster"}})),
			observed(controller, ready()),
		},
		expected: append([]object{
			withStatus(xr, exactlyWithConditions(object{"clusterName": "platform-ref-aws-cluster"})),
			defaultNetwork(id, region),
			withLabels(defaultEKS(id, region), deletionOrdering()),
			defaultOss(id),
			gitops,
			controller,
		}, usages(id)...),
	}
}

// gateCases: the AWSLBController waits for a Ready EKS, the Oss and the Flux for a Ready AWSLBController. What exists stays,
// whatever became of what it waited for. A render is slow, so these tests and those of the VPC's ID also go through the
// regions, each with one of its own.
func gateCases() []testCase {
	const id = "gates"
	type state struct {
		kind   string
		status object
	}
	gates := []struct {
		name     string
		region   string
		observed []state
		composed []string
	}{
		{name: "nothing-observed", region: "us-east-1"},
		{name: "eks-not-ready", region: "us-east-2", observed: []state{{"EKS", notReady()}}},
		{
			name:     "eks-ready",
			region:   "us-west-1",
			observed: []state{{"EKS", ready()}},
			composed: []string{"AWSLBController"},
		},
		{
			name:     "lb-controller-exists",
			region:   "eu-west-2",
			observed: []state{{"EKS", notReady()}, {"AWSLBController", notReady()}},
			composed: []string{"AWSLBController"},
		},
		{
			name:     "lb-controller-ready",
			region:   "eu-central-1",
			observed: []state{{"EKS", notReady()}, {"AWSLBController", ready()}},
			composed: []string{"AWSLBController", "Flux", "Oss"},
		},
		{
			name:     "only-flux-exists",
			region:   "ap-southeast-1",
			observed: []state{{"Flux", ready()}},
			composed: []string{"Flux"},
		},
		{
			name:     "only-oss-exists",
			region:   "ap-southeast-2",
			observed: []state{{"Oss", ready()}},
			composed: []string{"Oss"},
		},
	}

	var cases []testCase
	for _, gate := range gates {
		byKind := map[string]object{
			"EKS":             defaultEKS(id, gate.region),
			"AWSLBController": defaultLBController(id, gate.region),
			"Flux":            defaultFlux(id),
			"Oss":             defaultOss(id),
		}
		c := testCase{
			name: "test-cluster-gate-" + gate.name,
			xr:   clusterXR(id, object{"region": gate.region}),
			expected: append([]object{
				// Neither the EKS nor the Network has reported anything
				withStatus(cluster(id, id, gate.composed...), exactlyWithConditions(nil)),
				defaultNetwork(id, gate.region),
				withLabels(byKind["EKS"], deletionOrdering()),
			}, usages(id)...),
		}
		for _, o := range gate.observed {
			c.observed = append(c.observed, observed(byKind[o.kind], o.status))
		}
		for _, kind := range gate.composed {
			c.expected = append(c.expected, byKind[kind])
		}
		cases = append(cases, c)
	}
	return cases
}

// readinessCases: the function marks the last three Usages as ready, since what they select may never exist, and leaves the
// other eight to what is observed. The message counts those eight: three by name and five more.
func readinessCases() []testCase {
	const id, region = "readiness", "us-west-2"
	awaited := append([]object{
		defaultNetwork(id, region),
		defaultEKS(id, region),
		defaultLBController(id, region),
		defaultFlux(id),
		defaultOss(id),
	}, usages(id)[:3]...)
	allComposed := cluster(id, id, "AWSLBController", "Flux", "Oss")

	readiness := func(name string, observedStatus, expectedStatus object) testCase {
		c := testCase{
			name:     name,
			xr:       clusterXR(id, nil),
			expected: []object{withStatus(allComposed, expectedStatus)},
		}
		for _, r := range awaited {
			c.observed = append(c.observed, observed(r, observedStatus))
		}
		return c
	}
	return []testCase{
		readiness("test-cluster-ready", ready(), object{
			"(conditions[?type == 'Ready'] | [0].status)": "True",
		}),
		readiness("test-cluster-not-ready", notReady(), object{
			"(conditions[?type == 'Ready'] | [0].status)":  "False",
			"(conditions[?type == 'Ready'] | [0].message)": "Unready resources: AWSLBController, EKS, Flux, and 5 more",
		}),
	}
}

// vpcIDCases: the AWSLBController gets the ID of the VPC as soon as the Network reports one.
func vpcIDCases() []testCase {
	const id = "vpc"
	return []testCase{
		{
			name: "test-cluster-vpc-id-of-unready-network",
			xr:   clusterXR(id, object{"region": "ap-northeast-1"}),
			observed: []object{
				observed(defaultEKS(id, "ap-northeast-1"), ready()),
				observed(defaultNetwork(id, "ap-northeast-1"), merge(notReady(), object{"vpcId": "vpc-0a1b2c3d"})),
			},
			expected: []object{
				defaultNetwork(id, "ap-northeast-1"),
				lbController(id, merge(defaultCommon("ap-northeast-1"), object{
					"vpcId":               "vpc-0a1b2c3d",
					"clusterNameSelector": clusterNameSelector(id),
				})),
			},
		},
		{
			name: "test-cluster-vpc-id-not-reported",
			xr:   clusterXR(id, object{"region": "ca-central-1"}),
			observed: []object{
				observed(defaultEKS(id, "ca-central-1"), ready()),
				observed(defaultNetwork(id, "ca-central-1"), ready()),
			},
			expected: []object{
				defaultNetwork(id, "ca-central-1"),
				defaultLBController(id, "ca-central-1"),
			},
		},
	}
}

// everyParameter sets every parameter to a value that is neither a default nor the example's, in another namespace.
// clusterName has no effect.
func everyParameter() testCase {
	const (
		id           = "every-parameter"
		principalARN = "arn:aws:iam::123456789012:role/admin"
	)
	common := object{
		"managementPolicies": []string{"Observe"},
		"providerConfigName": "other",
		"region":             "eu-west-1",
	}
	xr := clusterXR(id, merge(common, object{
		"clusterName": "ignored",
		"iam":         object{"principalArn": principalARN},
		"version":     "1.33",
		"nodes":       object{"count": 5, "instanceType": "m5.large"},
		"operators": object{
			"flux":       object{"version": "2.11.0"},
			"fluxSync":   object{"version": "1.8.0"},
			"prometheus": object{"version": "60.2.0"},
		},
		"gitops": object{"git": object{
			"interval": "7m0s",
			"timeout":  "90s",
			"url":      "ssh://git@example.com/fleet",
			"path":     "/clusters/prod",
			"ref":      object{"name": "refs/tags/v1.2.3"},
		}},
	}))
	controller := lbController(id, merge(common, object{
		"vpcId":               "vpc-0a1b2c3d",
		"clusterNameSelector": clusterNameSelector(id),
	}))
	c := testCase{
		name: "test-cluster-every-parameter",
		xr:   xr,
		observed: []object{
			observed(network(id, common), merge(ready(), object{"vpcId": "vpc-0a1b2c3d"})),
			observed(controller, ready()),
		},
		expected: append([]object{
			cluster(id, id, "AWSLBController", "Flux", "Oss"),
			network(id, common),
			withLabels(eks(id, merge(common, object{
				"version": "1.33",
				"nodes":   exactly(object{"count": 5, "instanceType": "m5.large"}),
				"iam":     exactly(object{"principalArn": principalARN}),
			})), deletionOrdering()),
			controller,
			oss(id, object{
				"managementPolicies": []string{"Observe"},
				"operators":          exactly(object{"prometheus": operator("60.2.0")}),
			}),
			flux(id, object{
				"managementPolicies": []string{"Observe"},
				"operators":          exactly(object{"flux": operator("2.11.0"), "fluxSync": operator("1.8.0")}),
				"source": exactly(object{"git": exactly(object{
					"interval": "7m0s",
					"timeout":  "90s",
					"url":      "ssh://git@example.com/fleet",
					"path":     "/clusters/prod",
					"ref":      exactly(object{"name": "refs/tags/v1.2.3"}),
				})}),
			}),
		}, usages(id)...),
	}
	for _, resource := range append([]object{c.xr}, c.observed...) {
		resource["metadata"].(object)["namespace"] = "team-a"
	}
	return c
}

// nameCases: names, identity and external name come from the id, not from the name of the Cluster. The first test composes
// the AWSLBController, the second the Oss and the Flux; an observed resource would bring its name along. Only the
// clusterNameSelector has another name: Crossplane labels what the Cluster composes with the name of the topmost XR. That is
// the Cluster itself, or in the third test the XR that composes it, whose name the Cluster's own label has.
func nameCases() []testCase {
	const id, region = "the-id", "us-west-2"
	named := func(name string) object {
		xr := clusterXR(id, nil)
		xr["metadata"].(object)["name"] = name
		return xr
	}
	controllerSelecting := func(topmostXR string) object {
		return lbController(id, merge(defaultCommon(region), object{"clusterNameSelector": clusterNameSelector(topmostXR)}))
	}
	return []testCase{
		{
			name:     "test-cluster-id-is-not-the-name",
			xr:       named("the-name"),
			observed: []object{observed(defaultEKS(id, region), ready())},
			expected: []object{
				cluster("the-name", id, "AWSLBController"),
				withLabels(defaultEKS(id, region), object{compositeLabel: "the-name"}),
				controllerSelecting("the-name"),
			},
		},
		{
			name:     "test-cluster-id-is-not-the-name-all-composed",
			xr:       named("the-name"),
			observed: []object{observed(defaultLBController(id, region), ready())},
			expected: append([]object{
				cluster("the-name", id, "AWSLBController", "Flux", "Oss"),
				defaultNetwork(id, region),
				defaultEKS(id, region),
				defaultOss(id),
				defaultFlux(id),
			}, usages(id)...),
		},
		{
			name:     "test-cluster-composed-by-another-xr",
			xr:       withLabels(named("top-abc12"), object{compositeLabel: "top"}),
			observed: []object{observed(defaultEKS(id, region), ready())},
			expected: []object{
				cluster("top-abc12", id, "AWSLBController"),
				withLabels(defaultEKS(id, region), object{compositeLabel: "top"}),
				controllerSelecting("top"),
			},
		},
	}
}

// edgeCases: what is left out, and empty values.
func edgeCases() []testCase {
	const id, region = "edge", "us-west-2"
	controllerReady := []object{observed(defaultLBController(id, region), ready())}
	return []testCase{
		{
			// Only what the XRD requires: its defaults fill in the rest
			name: "test-cluster-only-required",
			xr: object{
				"apiVersion": clusterAPIVersion,
				"kind":       "Cluster",
				"metadata":   object{"name": id, "namespace": "default"},
				"spec": object{"parameters": object{
					"id":     id,
					"region": region,
					"nodes":  object{"count": 3},
					"gitops": object{"git": object{"url": "https://example.com/git/repo", "ref": object{}}},
				}},
			},
			observed: controllerReady,
			expected: []object{
				cluster(id, id, "AWSLBController", "Flux", "Oss"),
				defaultNetwork(id, region),
				defaultEKS(id, region),
				defaultLBController(id, region),
				defaultOss(id),
				flux(id, object{
					"managementPolicies": []string{"*"},
					"operators":          defaultFluxOperators(),
					"source":             defaultSource("https://example.com/git/repo", nil),
				}),
			},
		},
		{
			name: "test-cluster-empty-values",
			xr: clusterXR(id, object{
				"managementPolicies": []string{},
				"providerConfigName": "",
				"iam":                object{},
			}),
			observed: controllerReady,
			expected: []object{
				defaultNetwork(id, region),
				defaultEKS(id, region),
				defaultLBController(id, region),
				defaultOss(id),
				defaultFlux(id),
			},
		},
		{
			name:     "test-cluster-only-prometheus",
			xr:       clusterXR(id, object{"operators": object{"prometheus": object{"version": "60.2.0"}}}),
			observed: controllerReady,
			expected: []object{
				ossWithOperators(id, exactly(object{"prometheus": operator("60.2.0")})),
				fluxWithOperators(id, exactly(nil)),
			},
		},
		{
			name:     "test-cluster-only-flux",
			xr:       clusterXR(id, object{"operators": object{"flux": object{}}}),
			observed: controllerReady,
			expected: []object{
				ossWithOperators(id, exactly(nil)),
				fluxWithOperators(id, exactly(object{"flux": operator("2.10.6")})),
			},
		},
	}
}

// labelCases: the AWSLBController composes a Usage that finds the EKS only by the label
// platform.upbound.io/deletion-ordering: enabled, and isn't ready while it finds none. So the EKS always has it, whatever the
// labels of the Cluster.
func labelCases() []testCase {
	const id = "label"
	label := func(name string, metadata object) testCase {
		xr := clusterXR(id, nil)
		xr["metadata"] = metadata
		return testCase{
			name:     name,
			xr:       xr,
			expected: []object{withLabels(defaultEKS(id, "us-west-2"), deletionOrdering())},
		}
	}
	return []testCase{
		label("test-cluster-without-deletion-ordering-label", object{"name": id, "namespace": "default"}),
		label("test-cluster-other-deletion-ordering-label", object{
			"name":      id,
			"namespace": "default",
			"labels":    object{deletionOrderingLabel: "disabled"},
		}),
	}
}

// regionCases: in a region that the function doesn't list, the subnets are in the zones a and b of that region.
func regionCases() []testCase {
	const id = "region"
	var cases []testCase
	for _, region := range []string{"eu-west-3", "sa-east-1"} {
		cases = append(cases, testCase{
			name:     "test-cluster-unlisted-region-" + region,
			xr:       clusterXR(id, object{"region": region}),
			expected: []object{defaultNetwork(id, region)},
		})
	}
	return cases
}

// statusCases: the status is what the EKS and the Network report, whether they are ready or not. Until they have a value they
// report null, an empty string or an empty list, and the Cluster leaves the field out.
func statusCases() []testCase {
	const (
		id, region  = "status", "us-west-2"
		clusterName = "status-1a2b3c4d5e6f"
		issuerURL   = "https://oidc.eks.us-west-2.amazonaws.com/id/0123456789ABCDEF"
	)
	status := func(name string, eksReports, networkReports, expected object) testCase {
		return testCase{
			name: "test-cluster-status-" + name,
			xr:   clusterXR(id, object{"clusterName": "ignored"}),
			observed: []object{
				observed(defaultEKS(id, region), merge(notReady(), object{"eks": eksReports})),
				observed(defaultNetwork(id, region), merge(notReady(), networkReports)),
			},
			expected: []object{withStatus(cluster(id, id), exactlyWithConditions(expected))},
		}
	}
	return []testCase{
		status("reported",
			object{
				"clusterName":   clusterName,
				"clusterArn":    "arn:aws:eks:us-west-2:123456789012:cluster/status-1a2b3c4d5e6f",
				"oidcIssuerUrl": issuerURL,
			},
			object{
				"subnetIds":        []string{"subnet-0a", "subnet-0b", "subnet-0c", "subnet-0d"},
				"publicSubnetIds":  []string{"subnet-0a", "subnet-0b"},
				"privateSubnetIds": []string{"subnet-0c", "subnet-0d"},
			},
			object{
				"clusterName":  clusterName,
				"oidcProvider": issuerURL,
				"subnetIds":    []string{"subnet-0a", "subnet-0b", "subnet-0c", "subnet-0d"},
			},
		),
		status("partly-reported",
			object{"clusterName": clusterName, "oidcIssuerUrl": ""},
			object{"subnetIds": []string{"subnet-0b"}},
			object{"clusterName": clusterName, "subnetIds": []string{"subnet-0b"}},
		),
		status("nothing-reported",
			object{"clusterName": nil, "oidcIssuerUrl": ""},
			object{"subnetIds": []string{}},
			nil,
		),
	}
}
