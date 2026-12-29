package main

// What a Cluster made by clusterXR composes in a region when it sets no other parameter: the defaults of the XRD.

func defaultCommon(region string) object {
	return object{"managementPolicies": []string{"*"}, "providerConfigName": "default", "region": region}
}

func defaultNetwork(id, region string) object {
	return network(id, defaultCommon(region))
}

// defaultEKS is without the label platform.upbound.io/deletion-ordering, which the tests of the example, of the gates, of
// every parameter and of the label itself add.
func defaultEKS(id, region string) object {
	return eks(id, merge(defaultCommon(region), object{
		"version": "1.32",
		"nodes":   exactly(object{"count": 3, "instanceType": "t3.small"}),
	}))
}

func defaultLBController(id, region string) object {
	return lbController(id, merge(defaultCommon(region), object{"clusterNameSelector": clusterNameSelector(id)}))
}

func defaultOss(id string) object {
	return ossWithOperators(id, exactly(object{"prometheus": operator("52.1.0")}))
}

func defaultFlux(id string) object {
	return fluxWithOperators(id, defaultFluxOperators())
}

func ossWithOperators(id string, operators object) object {
	return oss(id, object{"managementPolicies": []string{"*"}, "operators": operators})
}

func fluxWithOperators(id string, operators object) object {
	return flux(id, object{
		"managementPolicies": []string{"*"},
		"operators":          operators,
		"source":             defaultSource("https://example.com/git/repo", object{"name": "refs/heads/main"}),
	})
}

func defaultFluxOperators() object {
	return exactly(object{"flux": operator("2.10.6"), "fluxSync": operator("1.7.2")})
}

func operator(version string) object {
	return exactly(object{"version": version})
}

// defaultSource is a Git source with the default path, interval and timeout.
func defaultSource(url string, ref object) object {
	return exactly(object{"git": exactly(object{
		"interval": "5m0s",
		"timeout":  "60s",
		"path":     "/",
		"url":      url,
		"ref":      exactly(ref),
	})})
}

// clusterNameSelector finds the EKS cluster by the label that Crossplane puts on everything a topmost XR composes.
func clusterNameSelector(topmostXR string) object {
	return exactly(object{"matchLabels": exactly(object{compositeLabel: topmostXR})})
}

func deletionOrdering() object {
	return object{deletionOrderingLabel: "enabled"}
}
