package main

import (
	"fmt"
	"maps"
	"slices"
)

const (
	clusterAPIVersion    = "aws.platformref.upbound.io/v1alpha1"
	awsAPIVersion        = "aws.platform.upbound.io/v1alpha1"
	observeAPIVersion    = "observe.platform.upbound.io/v1alpha1"
	gitopsAPIVersion     = "gitops.platform.upbound.io/v1alpha1"
	protectionAPIVersion = "protection.crossplane.io/v1beta1"

	resourceNameAnnotation = "crossplane.io/composition-resource-name"
	externalNameAnnotation = "crossplane.io/external-name"
	compositeLabel         = "crossplane.io/composite"
	deletionOrderingLabel  = "platform.upbound.io/deletion-ordering"

	// exactKeys lists every key an object has. A key in parentheses is an expression that the test evaluates.
	exactKeys = "(sort(keys(@)))"
)

// An object is a resource, or a part of one, as a plain map: unlike the typed models it can carry an expression key.
type object = map[string]any

// exactly expects these fields and no others.
func exactly(fields object) object {
	return merge(fields, object{exactKeys: sortedKeys(fields)})
}

// exactlyWithConditions expects a status with these fields and no others next to the conditions, which Crossplane writes.
func exactlyWithConditions(fields object) object {
	return merge(fields, object{exactKeys: sortedKeys(merge(fields, object{"conditions": nil}))})
}

// sortedKeys is an empty list for no fields: a nil one would be written as null, which no list of keys equals.
func sortedKeys(fields object) []string {
	keys := slices.AppendSeq([]string{}, maps.Keys(fields))
	slices.Sort(keys)
	return keys
}

// merge returns the fields of all objects. For a field in more than one, the last one's value is used.
func merge(objects ...object) object {
	out := object{}
	for _, o := range objects {
		maps.Copy(out, o)
	}
	return out
}

func withLabels(resource, labels object) object {
	return merge(resource, object{"metadata": merge(resource["metadata"].(object), object{"labels": labels})})
}

func withStatus(resource, status object) object {
	return merge(resource, object{"status": status})
}

// metadata is that of a resource without an external name. The composition resource name is the resource's identity: with
// another one, Crossplane deletes the resource of a running Cluster and creates a new one. The expression stands beside the
// annotations: inside them it would turn off the match on the composition resource name.
func metadata(resourceName, name string) object {
	return object{
		"name":        name,
		"annotations": object{resourceNameAnnotation: resourceName},
		fmt.Sprintf("(annotations.%q == null)", externalNameAnnotation): true,
	}
}

// zones are the zones of the subnets in each region that the function lists, and in two that it doesn't. With another zone,
// the subnets of a running Cluster would be replaced.
var zones = map[string][2]string{
	"us-east-1":      {"us-east-1a", "us-east-1b"},
	"us-east-2":      {"us-east-2a", "us-east-2b"},
	"us-west-1":      {"us-west-1a", "us-west-1c"},
	"us-west-2":      {"us-west-2a", "us-west-2b"},
	"eu-west-1":      {"eu-west-1a", "eu-west-1b"},
	"eu-west-2":      {"eu-west-2a", "eu-west-2b"},
	"eu-central-1":   {"eu-central-1a", "eu-central-1b"},
	"ap-southeast-1": {"ap-southeast-1a", "ap-southeast-1b"},
	"ap-southeast-2": {"ap-southeast-2a", "ap-southeast-2b"},
	"ap-northeast-1": {"ap-northeast-1a", "ap-northeast-1c"},
	"ca-central-1":   {"ca-central-1a", "ca-central-1b"},
	// Not listed in the function
	"eu-west-3": {"eu-west-3a", "eu-west-3b"},
	"sa-east-1": {"sa-east-1a", "sa-east-1b"},
}

func subnets(region string) []object {
	z, ok := zones[region]
	if !ok {
		panic("no zones for region " + region)
	}
	subnet := func(zone, access, cidrBlock string) object {
		return exactly(object{"availabilityZone": zone, "type": access, "cidrBlock": cidrBlock})
	}
	return []object{
		subnet(z[0], "public", "192.168.0.0/18"),
		subnet(z[1], "public", "192.168.64.0/18"),
		subnet(z[0], "private", "192.168.128.0/18"),
		subnet(z[1], "private", "192.168.192.0/18"),
	}
}

// The five composed XRs. Their parameters are those given, those that depend only on the id, and no others.

func network(id string, parameters object) object {
	return object{
		"apiVersion": awsAPIVersion,
		"kind":       "Network",
		"metadata":   metadata("Network", id+"-network"),
		"spec": object{"parameters": exactly(merge(object{
			"id":           id,
			"subnets":      subnets(parameters["region"].(string)),
			"vpcCidrBlock": "192.168.0.0/16",
		}, parameters))},
	}
}

func eks(id string, parameters object) object {
	return object{
		"apiVersion": awsAPIVersion,
		"kind":       "EKS",
		"metadata": object{
			"name": id + "-eks",
			"annotations": object{
				resourceNameAnnotation: "EKS",
				externalNameAnnotation: id,
			},
		},
		"spec": object{"parameters": exactly(merge(object{"id": id, "naming": "Generated"}, parameters))},
	}
}

func lbController(id string, parameters object) object {
	return object{
		"apiVersion": awsAPIVersion,
		"kind":       "AWSLBController",
		"metadata":   metadata("AWSLBController", id+"-lb-controller"),
		"spec": object{"parameters": exactly(merge(object{
			"helm": exactly(object{"providerConfigName": id}),
		}, parameters))},
	}
}

func oss(id string, parameters object) object {
	return object{
		"apiVersion": observeAPIVersion,
		"kind":       "Oss",
		"metadata":   metadata("Oss", id+"-oss"),
		"spec":       object{"parameters": exactly(merge(object{"id": id}, parameters))},
	}
}

func flux(id string, parameters object) object {
	return object{
		"apiVersion": gitopsAPIVersion,
		"kind":       "Flux",
		"metadata":   metadata("Flux", id+"-flux"),
		"spec":       object{"parameters": exactly(merge(object{"providerConfigName": id}, parameters))},
	}
}

// usages are the six Usages. The last three have their own name as composition resource name.
func usages(id string) []object {
	composed := func(apiVersion, kind string) object {
		return exactly(object{
			"apiVersion":       apiVersion,
			"kind":             kind,
			"resourceSelector": exactly(object{"matchControllerRef": true}),
		})
	}
	labeledRelease := exactly(object{
		"apiVersion": "helm.m.crossplane.io/v1beta1",
		"kind":       "Release",
		"resourceSelector": exactly(object{
			"matchLabels": exactly(object{deletionOrderingLabel: "enabled"}),
		}),
	})
	usage := func(resourceName, name string, of, by object) object {
		return object{
			"apiVersion": protectionAPIVersion,
			"kind":       "Usage",
			"metadata":   metadata(resourceName, name),
			"spec":       exactly(object{"replayDeletion": true, "of": of, "by": by}),
		}
	}
	var (
		networkXR      = composed(awsAPIVersion, "Network")
		eksXR          = composed(awsAPIVersion, "EKS")
		lbControllerXR = composed(awsAPIVersion, "AWSLBController")
		ossXR          = composed(observeAPIVersion, "Oss")
		fluxXR         = composed(gitopsAPIVersion, "Flux")
	)
	return []object{
		usage("usageXNetworkByEKS", id+"-network-by-eks", networkXR, eksXR),
		usage("usageXEksByFlux", id+"-eks-by-flux", eksXR, fluxXR),
		usage("usageXEksByOss", id+"-eks-by-oss", eksXR, ossXR),
		usage(id+"-eks-by-labeled-release", id+"-eks-by-labeled-release", eksXR, labeledRelease),
		usage(id+"-lb-controller-by-labeled-app", id+"-lb-controller-by-labeled-app", lbControllerXR, labeledRelease),
		usage(id+"-lb-controller-by-flux", id+"-lb-controller-by-flux", lbControllerXR, fluxXR),
	}
}

// cluster is the Cluster itself. Its resourceRefs list everything that is composed, so a resource too many fails here. Eight
// resources are always composed; gated names those of AWSLBController, Flux and Oss that are composed as well.
func cluster(name, id string, gated ...string) object {
	refs := []object{}
	add := func(apiVersion, kind, suffix string) {
		refs = append(refs, object{"apiVersion": apiVersion, "kind": kind, "name": id + "-" + suffix})
	}
	addGated := func(apiVersion, kind, suffix string) {
		if slices.Contains(gated, kind) {
			add(apiVersion, kind, suffix)
		}
	}
	// In the order in which Crossplane writes them
	addGated(awsAPIVersion, "AWSLBController", "lb-controller")
	add(awsAPIVersion, "EKS", "eks")
	add(awsAPIVersion, "Network", "network")
	addGated(gitopsAPIVersion, "Flux", "flux")
	addGated(observeAPIVersion, "Oss", "oss")
	for _, suffix := range []string{
		"eks-by-flux", "eks-by-labeled-release", "eks-by-oss",
		"lb-controller-by-flux", "lb-controller-by-labeled-app", "network-by-eks",
	} {
		add(protectionAPIVersion, "Usage", suffix)
	}
	return object{
		"apiVersion": clusterAPIVersion,
		"kind":       "Cluster",
		"metadata":   object{"name": name},
		"spec":       object{"crossplane": object{"resourceRefs": refs}},
	}
}
