package main

// statusOf is the XR's status by field path. A field is left out until the EKS
// or the Network reports its value: the XRD's fields don't take a null.
func statusOf(in *input) map[string]any {
	status := map[string]any{}
	if in.clusterName != "" {
		status["status.clusterName"] = in.clusterName
	}
	if in.oidcIssuerURL != "" {
		status["status.oidcProvider"] = in.oidcIssuerURL
	}
	if len(in.subnetIDs) > 0 {
		status["status.subnetIds"] = in.subnetIDs
	}
	return status
}
