"""
What the function composes for a Cluster, as plain maps: the expectations of the tests in main.k.

They are maps and not models, because a model adds its own defaults to an expectation without showing them,
and can't carry the expression keys that assert what must be absent.
"""

# The map has these keys and no others. A key in parentheses is an expression that the test evaluates.
only = lambda fields: {str:} -> {str:} {
    fields | {"(sort(keys(@)))" = sorted([key for key in fields])}
}

# The composition resource name is the resource's identity: with another one, Crossplane deletes the resource
# of a running Cluster and creates a new one.
_metadata = lambda key: str, name: str -> {str:} {
    {
        name = name
        annotations = {"crossplane.io/composition-resource-name" = key}
        "(annotations.\"crossplane.io/external-name\" == null)" = True
    }
}

# The zones of the subnets in each region that the function lists, and in two that it doesn't. With another zone, the
# subnets of a running Cluster would be replaced.
_zones = {
    "us-east-1" = ["us-east-1a", "us-east-1b"]
    "us-east-2" = ["us-east-2a", "us-east-2b"]
    "us-west-1" = ["us-west-1a", "us-west-1c"]
    "us-west-2" = ["us-west-2a", "us-west-2b"]
    "eu-west-1" = ["eu-west-1a", "eu-west-1b"]
    "eu-west-2" = ["eu-west-2a", "eu-west-2b"]
    "eu-central-1" = ["eu-central-1a", "eu-central-1b"]
    "ap-southeast-1" = ["ap-southeast-1a", "ap-southeast-1b"]
    "ap-southeast-2" = ["ap-southeast-2a", "ap-southeast-2b"]
    "ap-northeast-1" = ["ap-northeast-1a", "ap-northeast-1c"]
    "ca-central-1" = ["ca-central-1a", "ca-central-1b"]
    # Not listed in the function
    "eu-west-3" = ["eu-west-3a", "eu-west-3b"]
    "sa-east-1" = ["sa-east-1a", "sa-east-1b"]
}

_subnet = lambda zone: str, access: str, cidrBlock: str -> {str:} {
    only({availabilityZone = zone, type = access, cidrBlock = cidrBlock})
}

_subnets = lambda region: str -> [{str:}] {
    zones = _zones[region]
    [
        _subnet(zones[0], "public", "192.168.0.0/18")
        _subnet(zones[1], "public", "192.168.64.0/18")
        _subnet(zones[0], "private", "192.168.128.0/18")
        _subnet(zones[1], "private", "192.168.192.0/18")
    ]
}

network = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "Network"
        metadata = _metadata("Network", id + "-network")
        spec.parameters = only({
            id = id
            subnets = _subnets(parameters.region)
            vpcCidrBlock = "192.168.0.0/16"
            **parameters
        })
    }
}

eks = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "EKS"
        metadata = {
            name = id + "-eks"
            annotations = {
                "crossplane.io/composition-resource-name" = "EKS"
                "crossplane.io/external-name" = id
            }
        }
        spec.parameters = only({
            id = id
            naming = "Generated"
            **parameters
        })
    }
}

lbController = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "AWSLBController"
        metadata = _metadata("AWSLBController", id + "-lb-controller")
        spec.parameters = only({
            helm = only({providerConfigName = id})
            **parameters
        })
    }
}

oss = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "observe.platform.upbound.io/v1alpha1"
        kind = "Oss"
        metadata = _metadata("Oss", id + "-oss")
        spec.parameters = only({
            id = id
            **parameters
        })
    }
}

flux = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "gitops.platform.upbound.io/v1alpha1"
        kind = "Flux"
        metadata = _metadata("Flux", id + "-flux")
        spec.parameters = only({
            providerConfigName = id
            **parameters
        })
    }
}

_composed = lambda apiVersion: str, kind: str -> {str:} {
    only({
        apiVersion = apiVersion
        kind = kind
        resourceSelector = only({matchControllerRef = True})
    })
}

_labeledRelease = only({
    apiVersion = "helm.m.crossplane.io/v1beta1"
    kind = "Release"
    resourceSelector = only({
        matchLabels = only({"platform.upbound.io/deletion-ordering" = "enabled"})
    })
})

_usage = lambda key: str, name: str, used: {str:}, by: {str:} -> {str:} {
    {
        apiVersion = "protection.crossplane.io/v1beta1"
        kind = "Usage"
        metadata = _metadata(key, name)
        spec = only({
            replayDeletion = True
            of = used
            by = by
        })
    }
}

# The last three have their own name as composition resource name.
usages = lambda id: str -> [{str:}] {
    _network = _composed("aws.platform.upbound.io/v1alpha1", "Network")
    _eks = _composed("aws.platform.upbound.io/v1alpha1", "EKS")
    _lbController = _composed("aws.platform.upbound.io/v1alpha1", "AWSLBController")
    _oss = _composed("observe.platform.upbound.io/v1alpha1", "Oss")
    _flux = _composed("gitops.platform.upbound.io/v1alpha1", "Flux")
    [
        _usage("usageXNetworkByEKS", id + "-network-by-eks", _network, _eks)
        _usage("usageXEksByFlux", id + "-eks-by-flux", _eks, _flux)
        _usage("usageXEksByOss", id + "-eks-by-oss", _eks, _oss)
        _usage(id + "-eks-by-labeled-release", id + "-eks-by-labeled-release", _eks, _labeledRelease)
        _usage(id + "-lb-controller-by-labeled-app", id + "-lb-controller-by-labeled-app", _lbController, _labeledRelease)
        _usage(id + "-lb-controller-by-flux", id + "-lb-controller-by-flux", _lbController, _flux)
    ]
}

# The Cluster itself. Its resourceRefs list everything that is composed, so a resource too many fails here. Eight
# resources are always composed; gated names those of AWSLBController, Flux and Oss that are composed as well.
cluster = lambda name: str, id: str, gated: [str] -> {str:} {
    _refs = [
        ["aws.platform.upbound.io/v1alpha1", "AWSLBController", "lb-controller"]
        ["aws.platform.upbound.io/v1alpha1", "EKS", "eks"]
        ["aws.platform.upbound.io/v1alpha1", "Network", "network"]
        ["gitops.platform.upbound.io/v1alpha1", "Flux", "flux"]
        ["observe.platform.upbound.io/v1alpha1", "Oss", "oss"]
        ["protection.crossplane.io/v1beta1", "Usage", "eks-by-flux"]
        ["protection.crossplane.io/v1beta1", "Usage", "eks-by-labeled-release"]
        ["protection.crossplane.io/v1beta1", "Usage", "eks-by-oss"]
        ["protection.crossplane.io/v1beta1", "Usage", "lb-controller-by-flux"]
        ["protection.crossplane.io/v1beta1", "Usage", "lb-controller-by-labeled-app"]
        ["protection.crossplane.io/v1beta1", "Usage", "network-by-eks"]
    ]
    {
        apiVersion = "aws.platformref.upbound.io/v1alpha1"
        kind = "Cluster"
        metadata.name = name
        spec.crossplane.resourceRefs = [
            {apiVersion = ref[0], kind = ref[1], name = "${id}-${ref[2]}"}
            for ref in _refs if ref[1] not in ["AWSLBController", "Flux", "Oss"] or ref[1] in gated
        ]
    }
}

# The status of the Cluster has these fields, the conditions, and no others.
status = lambda fields: {str:} -> {str:} {
    fields | {"(sort(keys(@)))" = sorted(["conditions"] + [key for key in fields])}
}
