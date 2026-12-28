package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// availabilityZones are the zones of the subnets. Don't change an entry: another
// zone replaces the subnets of a running cluster. A region that isn't listed gets
// its zones a and b; add one here only if it lacks either.
var availabilityZones = map[string][2]string{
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
}

// network is the VPC with a public and a private subnet in each of two zones.
type network struct{ noValidate }

func (network) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyNetwork: &platformawsv1alpha1.Network{
			APIVersion: ptr.To(platformawsv1alpha1.NetworkAPIVersionawsPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformawsv1alpha1.NetworkKindNetwork),
			Metadata:   in.metadata("network"),
			Spec: &platformawsv1alpha1.NetworkSpec{Parameters: &platformawsv1alpha1.NetworkSpecParameters{
				ID:                 ptr.To(in.id),
				Region:             ptr.To(in.region),
				ManagementPolicies: policies[platformawsv1alpha1.NetworkSpecParametersManagementPoliciesItem](in.parameters),
				ProviderConfigName: ptr.To(in.providerConfigName),
				VpcCidrBlock:       ptr.To("192.168.0.0/16"),
				Subnets:            subnets(in.region),
			}},
		},
	})
	return built{resources: resources}, err
}

func subnets(region string) *[]platformawsv1alpha1.NetworkSpecParametersSubnetsItem {
	zones, ok := availabilityZones[region]
	if !ok {
		zones = [2]string{region + "a", region + "b"}
	}
	subnet := func(zone string, access platformawsv1alpha1.NetworkSpecParametersSubnetsItemType, cidrBlock string) platformawsv1alpha1.NetworkSpecParametersSubnetsItem {
		return platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
			AvailabilityZone: ptr.To(zone),
			Type:             ptr.To(access),
			CidrBlock:        ptr.To(cidrBlock),
		}
	}
	return &[]platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
		subnet(zones[0], platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypepublic, "192.168.0.0/18"),
		subnet(zones[1], platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypepublic, "192.168.64.0/18"),
		subnet(zones[0], platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypeprivate, "192.168.128.0/18"),
		subnet(zones[1], platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypeprivate, "192.168.192.0/18"),
	}
}
