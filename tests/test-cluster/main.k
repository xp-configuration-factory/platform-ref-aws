
import models.io.upbound.dev.meta.v1alpha1 as metav1alpha1
import models.io.upbound.platform.aws.v1alpha1 as awsplatformv1alpha1
import models.io.upbound.platform.observe.v1alpha1 as observev1alpha1
import models.io.upbound.platform.gitops.v1alpha1 as gitopsv1alpha1
import models.io.upbound.platformref.aws.v1alpha1 as platformrefawsv1alpha1
import expected

_items = [
    metav1alpha1.CompositionTest{
        metadata.name: "test-cluster"
        spec = {
            assertResources: [
                # Cluster for main composite resource
                platformrefawsv1alpha1.Cluster{
                    metadata.name: "platform-ref-aws"
                    spec = {
                        # Everything that is composed, so a resource too many fails here
                        crossplane.resourceRefs = [
                            {apiVersion: "aws.platform.upbound.io/v1alpha1", kind: "AWSLBController", name: "platform-ref-aws-lb-controller"}
                            {apiVersion: "aws.platform.upbound.io/v1alpha1", kind: "EKS", name: "platform-ref-aws-eks"}
                            {apiVersion: "aws.platform.upbound.io/v1alpha1", kind: "Network", name: "platform-ref-aws-network"}
                            {apiVersion: "gitops.platform.upbound.io/v1alpha1", kind: "Flux", name: "platform-ref-aws-flux"}
                            {apiVersion: "observe.platform.upbound.io/v1alpha1", kind: "Oss", name: "platform-ref-aws-oss"}
                            {apiVersion: "protection.crossplane.io/v1beta1", kind: "Usage", name: "platform-ref-aws-eks-by-flux"}
                            {apiVersion: "protection.crossplane.io/v1beta1", kind: "Usage", name: "platform-ref-aws-eks-by-labeled-release"}
                            {apiVersion: "protection.crossplane.io/v1beta1", kind: "Usage", name: "platform-ref-aws-eks-by-oss"}
                            {apiVersion: "protection.crossplane.io/v1beta1", kind: "Usage", name: "platform-ref-aws-lb-controller-by-flux"}
                            {apiVersion: "protection.crossplane.io/v1beta1", kind: "Usage", name: "platform-ref-aws-lb-controller-by-labeled-app"}
                            {apiVersion: "protection.crossplane.io/v1beta1", kind: "Usage", name: "platform-ref-aws-network-by-eks"}
                        ]
                        parameters = {
                            id: "platform-ref-aws"
                            region: "us-west-2"
                            version: "1.32"
                            providerConfigName: "default"
                            nodes = {
                                count: 3
                                instanceType: "t3.small"
                            }
                            operators = {
                                flux = {
                                    version: "2.10.6"
                                }
                                fluxSync = {
                                    version: "1.7.2"
                                }
                                prometheus = {
                                    version: "52.1.0"
                                }
                            }
                            gitops = {
                                git = {
                                    interval: "5m0s"
                                    timeout: "60s"
                                    url: "https://github.com/upbound/platform-ref-aws/"
                                    path: "/"
                                    ref = {
                                        name: "refs/heads/main"
                                    }
                                }
                            }

                        }
                    }
                }
                # Network for AWS networking
                awsplatformv1alpha1.Network{
                    metadata = {
                        name: "platform-ref-aws-network"
                        annotations = {
                            "crossplane.io/composition-resource-name": "Network"
                        }
                    }
                    spec = {
                        parameters = {
                            id: "platform-ref-aws"
                            region: "us-west-2"
                            managementPolicies: ["*"]
                            providerConfigName: "default"
                            subnets = [
                                {
                                    availabilityZone = "us-west-2a"
                                    type = "public"
                                    cidrBlock = "192.168.0.0/18"
                                }
                                {
                                    availabilityZone = "us-west-2b"
                                    type = "public"
                                    cidrBlock = "192.168.64.0/18"
                                }
                                {
                                    availabilityZone = "us-west-2a"
                                    type = "private"
                                    cidrBlock = "192.168.128.0/18"
                                }
                                {
                                    availabilityZone = "us-west-2b"
                                    type = "private"
                                    cidrBlock = "192.168.192.0/18"
                                }
                            ]
                        }
                    }
                },
                # EKS for Amazon EKS
                awsplatformv1alpha1.EKS{
                    metadata = {
                        name: "platform-ref-aws-eks"
                        labels = {
                            "platform.upbound.io/deletion-ordering": "enabled"
                        }
                        annotations = {
                            "crossplane.io/composition-resource-name": "EKS"
                            "crossplane.io/external-name": "platform-ref-aws"
                        }
                    }
                    spec = {
                        parameters = {
                            id: "platform-ref-aws"
                            region: "us-west-2"
                            managementPolicies: ["*"]
                            providerConfigName: "default"
                            version: "1.32"
                            nodes = {
                                count: 3
                                instanceType: "t3.small"
                            }
                        }
                    }
                },
                # Oss for observability stack
                observev1alpha1.Oss{
                    metadata = {
                        name: "platform-ref-aws-oss"
                        annotations = {
                            "crossplane.io/composition-resource-name": "Oss"
                        }
                    }
                    spec = {
                        parameters = {
                            managementPolicies: ["*"]
                            id: "platform-ref-aws"
                            operators = {
                                prometheus = {
                                    version: "52.1.0"
                                }
                            }
                        }
                    }
                },
                # Flux for GitOps
                gitopsv1alpha1.Flux{
                    metadata = {
                        name: "platform-ref-aws-flux"
                        annotations = {
                            "crossplane.io/composition-resource-name": "Flux"
                        }
                    }
                    spec = {
                        parameters = {
                            managementPolicies: ["*"]
                            providerConfigName: "platform-ref-aws"
                            operators = {
                                flux = {
                                    version: "2.10.6"
                                }
                                fluxSync = {
                                    version: "1.7.2"
                                }
                            }
                            source = {
                                git = {
                                    interval: "5m0s"
                                    timeout: "60s"
                                    url: "https://github.com/upbound/platform-ref-aws/"
                                    path: "/"
                                    ref = {
                                        name: "refs/heads/main"
                                    }
                                }
                            }
                        }
                    }
                },
                # AWSLBController for Load Balancer Controller
                awsplatformv1alpha1.AWSLBController{
                    metadata = {
                        name: "platform-ref-aws-lb-controller"
                        annotations = {
                            "crossplane.io/composition-resource-name": "AWSLBController"
                        }
                    }
                    spec = {
                        parameters = {
                            providerConfigName: "default"
                            managementPolicies: ["*"]
                            helm = {
                                providerConfigName: "platform-ref-aws"
                            }
                            region: "us-west-2"
                            clusterNameSelector = {
                                matchLabels = {
                                    "crossplane.io/composite" = "platform-ref-aws"
                                }
                            }
                            vpcId: "vpc-test123"
                        }
                    }
                },
                # Usage resources for dependency management (untyped objects)
                {
                    apiVersion: "protection.crossplane.io/v1beta1"
                    kind: "Usage"
                    metadata = {
                        name: "platform-ref-aws-network-by-eks"
                        annotations = {
                            "crossplane.io/composition-resource-name": "usageXNetworkByEKS"
                        }
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "EKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                        of = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "Network"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                {
                    apiVersion: "protection.crossplane.io/v1beta1"
                    kind: "Usage"
                    metadata = {
                        name: "platform-ref-aws-eks-by-flux"
                        annotations = {
                            "crossplane.io/composition-resource-name": "usageXEksByFlux"
                        }
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "gitops.platform.upbound.io/v1alpha1"
                            kind: "Flux"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                        of = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "EKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                {
                    apiVersion: "protection.crossplane.io/v1beta1"
                    kind: "Usage"
                    metadata = {
                        name: "platform-ref-aws-eks-by-oss"
                        annotations = {
                            "crossplane.io/composition-resource-name": "usageXEksByOss"
                        }
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "observe.platform.upbound.io/v1alpha1"
                            kind: "Oss"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                        of = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "EKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                {
                    apiVersion: "protection.crossplane.io/v1beta1"
                    kind: "Usage"
                    metadata = {
                        name: "platform-ref-aws-eks-by-labeled-release"
                        annotations = {
                            "crossplane.io/composition-resource-name": "platform-ref-aws-eks-by-labeled-release"
                        }
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "helm.m.crossplane.io/v1beta1"
                            kind: "Release"
                            resourceSelector = {
                                matchLabels = {
                                    "platform.upbound.io/deletion-ordering": "enabled"
                                }
                            }
                        }
                        of = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "EKS"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                {
                    apiVersion: "protection.crossplane.io/v1beta1"
                    kind: "Usage"
                    metadata = {
                        name: "platform-ref-aws-lb-controller-by-labeled-app"
                        annotations = {
                            "crossplane.io/composition-resource-name": "platform-ref-aws-lb-controller-by-labeled-app"
                        }
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "helm.m.crossplane.io/v1beta1"
                            kind: "Release"
                            resourceSelector = {
                                matchLabels = {
                                    "platform.upbound.io/deletion-ordering": "enabled"
                                }
                            }
                        }
                        of = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "AWSLBController"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                },
                {
                    apiVersion: "protection.crossplane.io/v1beta1"
                    kind: "Usage"
                    metadata = {
                        name: "platform-ref-aws-lb-controller-by-flux"
                        annotations = {
                            "crossplane.io/composition-resource-name": "platform-ref-aws-lb-controller-by-flux"
                        }
                    }
                    spec = {
                        replayDeletion: True
                        by = {
                            apiVersion: "gitops.platform.upbound.io/v1alpha1"
                            kind: "Flux"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                        of = {
                            apiVersion: "aws.platform.upbound.io/v1alpha1"
                            kind: "AWSLBController"
                            resourceSelector = {
                                matchControllerRef: True
                            }
                        }
                    }
                }
            ]
            observedResources: [
                # Network with VPC ID in status
                awsplatformv1alpha1.Network{
                    metadata = {
                        name: "platform-ref-aws-network"
                        namespace: "default"
                        annotations = {
                            "crossplane.io/composition-resource-name" = "Network"
                        }
                    }
                    spec = {
                        parameters = {
                            id: "platform-ref-aws"
                            region: "us-west-2"
                            managementPolicies: ["*"]
                            providerConfigName: "default"
                            subnets = [
                                {
                                    availabilityZone = "us-west-2a"
                                    type = "public"
                                    cidrBlock = "192.168.0.0/18"
                                }
                                {
                                    availabilityZone = "us-west-2b"
                                    type = "public"
                                    cidrBlock = "192.168.64.0/18"
                                }
                                {
                                    availabilityZone = "us-west-2a"
                                    type = "private"
                                    cidrBlock = "192.168.128.0/18"
                                }
                                {
                                    availabilityZone = "us-west-2b"
                                    type = "private"
                                    cidrBlock = "192.168.192.0/18"
                                }
                            ]
                        }
                    }
                    status = {
                        vpcId: "vpc-test123"
                    }
                },
                # Flux with Ready condition to trigger AWSLBController creation
                gitopsv1alpha1.Flux{
                    metadata = {
                        name: "platform-ref-aws-flux"
                        namespace: "default"
                        annotations = {
                            "crossplane.io/composition-resource-name" = "Flux"
                        }
                    }
                    spec = {
                        parameters = {
                            managementPolicies: ["*"]
                            providerConfigName: "platform-ref-aws"
                            operators = {
                                flux = {
                                    version: "2.10.6"
                                }
                                fluxSync = {
                                    version: "1.7.2"
                                }
                            }
                            source = {
                                git = {
                                    interval: "5m0s"
                                    timeout: "60s"
                                    url: "https://github.com/upbound/platform-ref-aws/"
                                    path: "/"
                                    ref = {
                                        name: "refs/heads/main"
                                    }
                                }
                            }
                        }
                    }
                    status = {
                        conditions = [
                            {
                                type = "Ready"
                                status = "True"
                                reason = "Available"
                                lastTransitionTime = "2025-08-13T22:30:00Z"
                            }
                        ]
                    }
                },
                # EKS with Ready condition to trigger all Helm releases creation
                awsplatformv1alpha1.EKS{
                    metadata = {
                        name: "platform-ref-aws-eks"
                        namespace: "default"
                        annotations = {
                            "crossplane.io/composition-resource-name" = "EKS"
                        }
                    }
                    spec = {
                        parameters = {
                            id: "platform-ref-aws"
                            region: "us-west-2"
                            managementPolicies: ["*"]
                            providerConfigName: "default"
                            version: "1.32"
                            nodes = {
                                count: 3
                                instanceType: "t3.small"
                            }
                        }
                    }
                    status = {
                        conditions = [
                            {
                                type = "Ready"
                                status = "True"
                                reason = "Available"
                                lastTransitionTime = "2025-08-13T23:00:00Z"
                            }
                        ]
                        eks = {
                            clusterName: "platform-ref-aws-cluster"
                        }
                    }
                },
                # AWSLBController with Ready condition to trigger Flux and OSS creation
                awsplatformv1alpha1.AWSLBController{
                    metadata = {
                        name: "platform-ref-aws-lb-controller"
                        namespace: "default"
                        annotations = {
                            "crossplane.io/composition-resource-name" = "AWSLBController"
                        }
                    }
                    spec = {
                        parameters = {
                            providerConfigName: "default"
                            managementPolicies: ["*"]
                            helm = {
                                providerConfigName: "platform-ref-aws"
                            }
                            region: "us-west-2"
                            clusterNameSelector = {
                                matchLabels = {
                                    "crossplane.io/composite" = "platform-ref-aws"
                                }
                            }
                            vpcId: "vpc-test123"
                        }
                    }
                    status = {
                        conditions = [
                            {
                                type = "Ready"
                                status = "True"
                                reason = "Available"
                                lastTransitionTime = "2025-08-13T23:15:00Z"
                            }
                        ]
                    }
                }
            ]
            compositionPath: "apis/clusters/composition.yaml"
            xrPath: "examples/cluster-xr.yaml"
            xrdPath: "apis/clusters/definition.yaml"
            timeoutSeconds: 120
            validate: False
        }
    }
]

# The tests below set what the example doesn't. Their expectations are in expected.k.

_git = {
    url = "https://example.com/git/repo"
    ref.name = "refs/heads/main"
}

# A Cluster with the parameters that the XRD requires and those given. Its name is its id.
_xr = lambda id: str, parameters: {str:} -> {str:} {
    {
        apiVersion = "aws.platformref.upbound.io/v1alpha1"
        kind = "Cluster"
        metadata = {
            name = id
            namespace = "default"
            labels = {"platform.upbound.io/deletion-ordering" = "enabled"}
        }
        spec.parameters = {
            id = id
            region = "us-west-2"
            nodes.count = 3
            gitops.git = _git
            **parameters
        }
    }
}

_conditions = lambda ready: str -> [{str:}] {
    [
        {type = "Synced", status = "True", reason = "ReconcileSuccess", lastTransitionTime = "2025-08-13T22:30:00Z"}
        {type = "Ready", status = ready, reason = "Test", lastTransitionTime = "2025-08-13T22:30:00Z"}
    ]
}

_isReady = {conditions = _conditions("True")}
_notReady = {conditions = _conditions("False")}

# An observed resource. It counts only with the name, the namespace and the composition resource name.
_observed = lambda resource: {str:}, status: {str:}, namespace: str -> {str:} {
    {
        apiVersion = resource.apiVersion
        kind = resource.kind
        metadata = {
            name = resource.metadata.name
            namespace = namespace
            annotations = {
                "crossplane.io/composition-resource-name" = resource.metadata.annotations["crossplane.io/composition-resource-name"]
            }
        }
        status = status
    }
}

_test = lambda name: str, xr: {str:}, observed: [{str:}], assertions: [{str:}] -> any {
    metav1alpha1.CompositionTest{
        metadata.name: "test-cluster-" + name
        spec = {
            assertResources: assertions
            observedResources: observed
            compositionPath: "apis/clusters/composition.yaml"
            xr: xr
            xrdPath: "apis/clusters/definition.yaml"
            timeoutSeconds: 120
            validate: False
        }
    }
}

# What a Cluster made by _xr composes in a region when it sets no other parameter: the defaults of the XRD.
_common = lambda region: str -> {str:} {
    {
        managementPolicies = ["*"]
        providerConfigName = "default"
        region = region
    }
}

_selector = lambda name: str -> {str:} {
    expected.only({matchLabels = expected.only({"crossplane.io/composite" = name})})
}

_deletionOrdering = {metadata.labels = {"platform.upbound.io/deletion-ordering" = "enabled"}}

_defaultNetwork = lambda id: str, region: str -> {str:} {
    expected.network(id, _common(region))
}

# Without the label platform.upbound.io/deletion-ordering, which the tests of the gates, of every parameter and of the
# label itself add.
_defaultEks = lambda id: str, region: str -> {str:} {
    expected.eks(id, {
        version = "1.32"
        nodes = expected.only({count = 3, instanceType = "t3.small"})
        **_common(region)
    })
}

_defaultLbController = lambda id: str, region: str -> {str:} {
    expected.lbController(id, {clusterNameSelector = _selector(id), **_common(region)})
}

_defaultOss = lambda id: str -> {str:} {
    expected.oss(id, {
        managementPolicies = ["*"]
        operators = expected.only({prometheus = expected.only({version = "52.1.0"})})
    })
}

_defaultSource = expected.only({
    git = expected.only({
        interval = "5m0s"
        timeout = "60s"
        path = "/"
        url = "https://example.com/git/repo"
        ref = expected.only({name = "refs/heads/main"})
    })
})

_defaultFlux = lambda id: str -> {str:} {
    expected.flux(id, {
        managementPolicies = ["*"]
        operators = expected.only({
            flux = expected.only({version = "2.10.6"})
            fluxSync = expected.only({version = "1.7.2"})
        })
        source = _defaultSource
    })
}

# The gates: the AWSLBController waits for a Ready EKS, the Oss and the Flux for a Ready AWSLBController. What
# exists stays, whatever became of what it waited for. A render is slow, so these tests and those of the VPC's ID
# also go through the regions, each with one of its own.
_gate = "gates"

_gates = [
    {name = "nothing-observed", region = "us-east-1", observed = {}, composed = []}
    {name = "eks-not-ready", region = "us-east-2", observed = {EKS = _notReady}, composed = []}
    {name = "eks-ready", region = "us-west-1", observed = {EKS = _isReady}, composed = ["AWSLBController"]}
    {
        name = "lb-controller-exists"
        region = "eu-west-2"
        observed = {EKS = _notReady, AWSLBController = _notReady}
        composed = ["AWSLBController"]
    }
    {
        name = "lb-controller-ready"
        region = "eu-central-1"
        observed = {EKS = _notReady, AWSLBController = _isReady}
        composed = ["AWSLBController", "Flux", "Oss"]
    }
    {name = "only-flux-exists", region = "ap-southeast-1", observed = {Flux = _isReady}, composed = ["Flux"]}
    {name = "only-oss-exists", region = "ap-southeast-2", observed = {Oss = _isReady}, composed = ["Oss"]}
]

_byKind = lambda id: str, region: str -> {str:} {
    {
        Network = _defaultNetwork(id, region)
        EKS = _defaultEks(id, region)
        AWSLBController = _defaultLbController(id, region)
        Flux = _defaultFlux(id)
        Oss = _defaultOss(id)
    }
}

_gateTests = [
    _test("gate-" + gate.name, _xr(_gate, {region = gate.region}), [
        _observed(_byKind(_gate, gate.region)[kind], status, "default") for kind, status in gate.observed
    ], [
        # Neither the EKS nor the Network has reported anything
        expected.cluster(_gate, _gate, gate.composed) | {status = expected.status({})}
        _defaultNetwork(_gate, gate.region)
        _defaultEks(_gate, gate.region) | _deletionOrdering
    ] + expected.usages(_gate) + [_byKind(_gate, gate.region)[kind] for kind in gate.composed])
    for gate in _gates
]

# Readiness: the function marks the last three Usages as ready, since what they select may never exist, and leaves the
# other eight to what is observed. The message counts those eight: three by name and five more.
_readiness = "readiness"

_awaited = [r for _, r in _byKind(_readiness, "us-west-2")] + expected.usages(_readiness)[0:3]

_readinessTests = [
    _test("ready", _xr(_readiness, {}), [_observed(r, _isReady, "default") for r in _awaited], [
        expected.cluster(_readiness, _readiness, ["AWSLBController", "Flux", "Oss"]) | {
            status = {"(conditions[?type == 'Ready'] | [0].status)" = "True"}
        }
    ])
    _test("not-ready", _xr(_readiness, {}), [_observed(r, _notReady, "default") for r in _awaited], [
        expected.cluster(_readiness, _readiness, ["AWSLBController", "Flux", "Oss"]) | {
            status = {
                "(conditions[?type == 'Ready'] | [0].status)" = "False"
                "(conditions[?type == 'Ready'] | [0].message)" = "Unready resources: AWSLBController, EKS, Flux, and 5 more"
            }
        }
    ])
]

# The AWSLBController gets the ID of the VPC as soon as the Network reports one.
_vpc = "vpc"

_vpcTests = [
    _test("vpc-id-of-unready-network", _xr(_vpc, {region = "ap-northeast-1"}), [
        _observed(_defaultEks(_vpc, "ap-northeast-1"), _isReady, "default")
        _observed(_defaultNetwork(_vpc, "ap-northeast-1"), {vpcId = "vpc-0a1b2c3d", **_notReady}, "default")
    ], [
        _defaultNetwork(_vpc, "ap-northeast-1")
        expected.lbController(_vpc, {
            vpcId = "vpc-0a1b2c3d"
            clusterNameSelector = _selector(_vpc)
            **_common("ap-northeast-1")
        })
    ])
    _test("vpc-id-not-reported", _xr(_vpc, {region = "ca-central-1"}), [
        _observed(_defaultEks(_vpc, "ca-central-1"), _isReady, "default")
        _observed(_defaultNetwork(_vpc, "ca-central-1"), _isReady, "default")
    ], [
        _defaultNetwork(_vpc, "ca-central-1")
        _defaultLbController(_vpc, "ca-central-1")
    ])
]

# Every parameter with a value that is neither a default nor the example's, in another namespace. clusterName has no
# effect.
_all = "every-parameter"

_allCommon = {
    managementPolicies = ["Observe"]
    providerConfigName = "other"
    region = "eu-west-1"
}

_allLbController = expected.lbController(_all, {
    vpcId = "vpc-0a1b2c3d"
    clusterNameSelector = _selector(_all)
    **_allCommon
})

_allTest = _test("every-parameter", _xr(_all, {
    clusterName = "ignored"
    iam.principalArn = "arn:aws:iam::123456789012:role/admin"
    version = "1.33"
    nodes = {count = 5, instanceType = "m5.large"}
    operators = {
        flux.version = "2.11.0"
        fluxSync.version = "1.8.0"
        prometheus.version = "60.2.0"
    }
    gitops.git = {
        interval = "7m0s"
        timeout = "90s"
        url = "ssh://git@example.com/fleet"
        path = "/clusters/prod"
        ref.name = "refs/tags/v1.2.3"
    }
    **_allCommon
}) | {metadata.namespace = "team-a"}, [
    _observed(expected.network(_all, _allCommon), {vpcId = "vpc-0a1b2c3d", **_isReady}, "team-a")
    _observed(_allLbController, _isReady, "team-a")
], [
    expected.cluster(_all, _all, ["AWSLBController", "Flux", "Oss"])
    expected.network(_all, _allCommon)
    expected.eks(_all, {
        version = "1.33"
        nodes = expected.only({count = 5, instanceType = "m5.large"})
        iam = expected.only({principalArn = "arn:aws:iam::123456789012:role/admin"})
        **_allCommon
    }) | _deletionOrdering
    _allLbController
    expected.oss(_all, {
        managementPolicies = ["Observe"]
        operators = expected.only({prometheus = expected.only({version = "60.2.0"})})
    })
    expected.flux(_all, {
        managementPolicies = ["Observe"]
        operators = expected.only({
            flux = expected.only({version = "2.11.0"})
            fluxSync = expected.only({version = "1.8.0"})
        })
        source = expected.only({
            git = expected.only({
                interval = "7m0s"
                timeout = "90s"
                url = "ssh://git@example.com/fleet"
                path = "/clusters/prod"
                ref = expected.only({name = "refs/tags/v1.2.3"})
            })
        })
    })
] + expected.usages(_all))

# Names, identity and external name come from the id, not from the name of the Cluster. The first test composes the
# AWSLBController, the second the Oss and the Flux; an observed resource would bring its name along. Only the
# clusterNameSelector has another name: Crossplane labels what the Cluster composes with the name of the topmost XR.
# That is the Cluster itself, or in the third test the XR that composes it, whose name the Cluster's own label has.
_nameTests = [
    _test("id-is-not-the-name", _xr("the-id", {}) | {metadata.name = "the-name"}, [
        _observed(_defaultEks("the-id", "us-west-2"), _isReady, "default")
    ], [
        expected.cluster("the-name", "the-id", ["AWSLBController"])
        _defaultEks("the-id", "us-west-2") | {metadata.labels = {"crossplane.io/composite" = "the-name"}}
        expected.lbController("the-id", {clusterNameSelector = _selector("the-name"), **_common("us-west-2")})
    ])
    _test("id-is-not-the-name-all-composed", _xr("the-id", {}) | {metadata.name = "the-name"}, [
        _observed(_defaultLbController("the-id", "us-west-2"), _isReady, "default")
    ], [
        expected.cluster("the-name", "the-id", ["AWSLBController", "Flux", "Oss"])
        _defaultNetwork("the-id", "us-west-2")
        _defaultEks("the-id", "us-west-2")
        _defaultOss("the-id")
        _defaultFlux("the-id")
    ] + expected.usages("the-id"))
    _test("composed-by-another-xr", _xr("the-id", {}) | {
        metadata.name = "top-abc12"
        metadata.labels = {"crossplane.io/composite" = "top"}
    }, [
        _observed(_defaultEks("the-id", "us-west-2"), _isReady, "default")
    ], [
        expected.cluster("top-abc12", "the-id", ["AWSLBController"])
        _defaultEks("the-id", "us-west-2") | {metadata.labels = {"crossplane.io/composite" = "top"}}
        expected.lbController("the-id", {clusterNameSelector = _selector("top"), **_common("us-west-2")})
    ])
]

# What is left out, and empty values.
_edge = "edge"

_edgeObserved = [_observed(_defaultLbController(_edge, "us-west-2"), _isReady, "default")]

_fluxWith = lambda operators: {str:} -> {str:} {
    expected.flux(_edge, {managementPolicies = ["*"], operators = operators, source = _defaultSource})
}

_ossWith = lambda operators: {str:} -> {str:} {
    expected.oss(_edge, {managementPolicies = ["*"], operators = operators})
}

_edgeTests = [
    # Only what the XRD requires: its defaults fill in the rest
    _test("only-required", {
        apiVersion = "aws.platformref.upbound.io/v1alpha1"
        kind = "Cluster"
        metadata = {name = _edge, namespace = "default"}
        spec.parameters = {
            id = _edge
            region = "us-west-2"
            nodes.count = 3
            gitops.git = {url = "https://example.com/git/repo", ref = {}}
        }
    }, _edgeObserved, [
        expected.cluster(_edge, _edge, ["AWSLBController", "Flux", "Oss"])
        _defaultNetwork(_edge, "us-west-2")
        _defaultEks(_edge, "us-west-2")
        _defaultLbController(_edge, "us-west-2")
        _defaultOss(_edge)
        expected.flux(_edge, {
            managementPolicies = ["*"]
            operators = expected.only({
                flux = expected.only({version = "2.10.6"})
                fluxSync = expected.only({version = "1.7.2"})
            })
            source = expected.only({
                git = expected.only({
                    interval = "5m0s"
                    timeout = "60s"
                    path = "/"
                    url = "https://example.com/git/repo"
                    ref = expected.only({})
                })
            })
        })
    ])
    _test("empty-values", _xr(_edge, {managementPolicies = [], providerConfigName = "", iam = {}}), _edgeObserved, [
        _defaultNetwork(_edge, "us-west-2")
        _defaultEks(_edge, "us-west-2")
        _defaultLbController(_edge, "us-west-2")
        _defaultOss(_edge)
        _defaultFlux(_edge)
    ])
    _test("only-prometheus", _xr(_edge, {operators.prometheus.version = "60.2.0"}), _edgeObserved, [
        _ossWith(expected.only({prometheus = expected.only({version = "60.2.0"})}))
        _fluxWith(expected.only({}))
    ])
    _test("only-flux", _xr(_edge, {operators.flux = {}}), _edgeObserved, [
        _ossWith(expected.only({}))
        _fluxWith(expected.only({flux = expected.only({version = "2.10.6"})}))
    ])
]

# The AWSLBController composes a Usage that finds the EKS only by the label platform.upbound.io/deletion-ordering: enabled,
# and isn't ready while it finds none. So the EKS always has it, whatever the labels of the Cluster.
_label = "label"

_labelTests = [
    _test("without-deletion-ordering-label", {
        **_xr(_label, {})
        metadata = {name = _label, namespace = "default"}
    }, [], [
        _defaultEks(_label, "us-west-2") | _deletionOrdering
    ])
    _test("other-deletion-ordering-label", {
        **_xr(_label, {})
        metadata = {
            name = _label
            namespace = "default"
            labels = {"platform.upbound.io/deletion-ordering" = "disabled"}
        }
    }, [], [
        _defaultEks(_label, "us-west-2") | _deletionOrdering
    ])
]

# In a region that the function doesn't list, the subnets are in the zones a and b of that region.
_region = "region"

_regionTests = [
    _test("unlisted-region-" + unlisted, _xr(_region, {region = unlisted}), [], [
        _defaultNetwork(_region, unlisted)
    ])
    for unlisted in ["eu-west-3", "sa-east-1"]
]

# The status: what the EKS and the Network report, whether they are ready or not. Until they have a value they report null,
# an empty string or an empty list, and the Cluster leaves the field out.
_status = "status"

_statusTest = lambda name: str, eks: {str:}, network: {str:}, status: {str:} -> any {
    _test("status-" + name, _xr(_status, {clusterName = "ignored"}), [
        _observed(_defaultEks(_status, "us-west-2"), {eks = eks, **_notReady}, "default")
        _observed(_defaultNetwork(_status, "us-west-2"), {**network, **_notReady}, "default")
    ], [
        expected.cluster(_status, _status, []) | {status = expected.status(status)}
    ])
}

_statusTests = [
    _statusTest("reported", {
        clusterName = "status-1a2b3c4d5e6f"
        clusterArn = "arn:aws:eks:us-west-2:123456789012:cluster/status-1a2b3c4d5e6f"
        oidcIssuerUrl = "https://oidc.eks.us-west-2.amazonaws.com/id/0123456789ABCDEF"
    }, {
        subnetIds = ["subnet-0a", "subnet-0b", "subnet-0c", "subnet-0d"]
        publicSubnetIds = ["subnet-0a", "subnet-0b"]
        privateSubnetIds = ["subnet-0c", "subnet-0d"]
    }, {
        clusterName = "status-1a2b3c4d5e6f"
        oidcProvider = "https://oidc.eks.us-west-2.amazonaws.com/id/0123456789ABCDEF"
        subnetIds = ["subnet-0a", "subnet-0b", "subnet-0c", "subnet-0d"]
    })
    _statusTest("partly-reported", {
        clusterName = "status-1a2b3c4d5e6f"
        oidcIssuerUrl = ""
    }, {
        subnetIds = ["subnet-0b"]
    }, {
        clusterName = "status-1a2b3c4d5e6f"
        subnetIds = ["subnet-0b"]
    })
    _statusTest("nothing-reported", {
        clusterName = None
        oidcIssuerUrl = ""
    }, {
        subnetIds = []
    }, {})
]

items = _items + _gateTests + _readinessTests + _vpcTests + [_allTest] + _nameTests + _edgeTests + _labelTests + _regionTests + _statusTests
