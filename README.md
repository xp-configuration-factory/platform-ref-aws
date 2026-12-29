# AWS Reference Platform

This repository contains a reference AWS Platform Configuration for
[Crossplane](https://crossplane.io/) built with [Upbound DevEx](https://docs.upbound.io/devex/). It's a great starting point for building
internal cloud platforms with AWS and offer a self-service API to your internal
development teams.

This platform offers APIs for setting up fully configured EKS clusters
with secure networking, AWS Load Balancer Controller, stateful cloud services (RDS Database) that can securely
connect to the EKS clusters, an Observability Stack, and a GitOps
System. All these components are built using cloud service tools from
the [Official Upbound Family AWS Provider](https://marketplace.upbound.io/providers/upbound/provider-family-aws).
App deployments can securely connect to the infrastructure they need using secrets
distributed directly to the app namespace.

## Architecture

This platform uses **Upbound DevEx** with:
- **Embedded Go Function**: A pipeline-mode composition with an embedded Go function ([functions/cluster](functions/cluster/)) instead of external patch-and-transform
- **Test-Driven Development**: Composition tests ([tests/test-cluster](tests/test-cluster/)) and an e2e test ([tests/e2etest-cluster](tests/e2etest-cluster/)), written in Go
- **Strong Typing**: Go models, generated from the API schemas, for type-safe resource definitions
- **Modern Workflow**: `up project build`, `up test run`, and `up composition render` commands

## Overview

This reference platform outlines a specialized API for generating an EKS cluster
([Cluster](apis/clusters/definition.yaml)) that composes XRs from these configurations:

* [upbound-configuration-aws-network](https://github.com/upbound/configuration-aws-network)
* [upbound-configuration-aws-eks](https://github.com/upbound/configuration-aws-eks)
* [upbound-configuration-aws-lb-controller](https://github.com/upbound/configuration-aws-lb-controller)
* [upbound-configuration-observability-oss](https://github.com/upbound/configuration-observability-oss)
* [upbound-configuration-gitops-flux](https://github.com/upbound/configuration-gitops-flux)

Two more configurations are installed with the platform. The `Cluster` doesn't compose
their XRs; you create them next to it:

* [upbound-configuration-aws-database](https://github.com/upbound/configuration-aws-database): `SQLInstance`, a database in the cluster's network
* [upbound-configuration-app](https://github.com/upbound/configuration-app): `App`, an application in the cluster

All of these APIs are namespaced XRs.

```mermaid
graph LR;
    MyApp(App: my-app)---MyCluster(Cluster: my-cluster);
    MyApp---MyDB(SQLInstance: my-db);
    MyDB---MyCluster;
    MyCluster---XRD1(XRD: Cluster);
    MyDB---XRD2(XRD: SQLInstance);
    MyApp---XRD3(XRD: App);
		subgraph Configuration:upbound/platform-ref-aws;
	    XRD1---Composition(EKS, Network, AWSLBController, Flux, Oss);
	    XRD2---Composition2(Composition);
	    XRD3---Composition3(Composition);
		end
		subgraph Provider:upbound/provider-family-aws
	    Composition---EC2.MRs(MRs: VPC, Subnet, SecurityGroup);
	    Composition---IAM.MRs(MRs: IAM Role);
	    Composition---EKS.MRs(MRs: EKS Cluster, ClusterAuth, NodeGroup, Addon, PodIdentityAssociation);
	    Composition2---RDS.MRs(MRs: RDS SubnetGroup, Instance);
		end
		subgraph Provider:upbound/provider-helm
	    Composition---Helm.MRs(MRs: Release);
	    Composition3---Helm.MRs;
		end

style MyApp color:#000,fill:#D68A82,stroke:#000,stroke-width:2px
style MyCluster color:#000,fill:#D68A82,stroke:#000,stroke-width:2px
style MyDB color:#000,fill:#D68A82,stroke:#000,stroke-width:2px
style Configuration:upbound/platform-ref-aws fill:#f1d16d,opacity:0.3
style Provider:upbound/provider-family-aws fill:#81CABB,opacity:0.3
style Provider:upbound/provider-helm fill:#81CABB,opacity:0.3
style XRD1 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px,stroke-dasharray: 5 5
style XRD2 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px,stroke-dasharray: 5 5
style XRD3 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px,stroke-dasharray: 5 5
style Composition color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px
style Composition2 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px
style Composition3 color:#000,fill:#f1d16d,stroke:#000,stroke-width:2px

style EC2.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style IAM.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style EKS.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style RDS.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
style Helm.MRs color:#000,fill:#81CABB,stroke:#000,stroke-width:2px
```

Learn more about Composite Resources in the [Crossplane
Docs](https://docs.crossplane.io/latest/composition/composite-resources/).

## Quickstart

### Installation

Install this platform from the [Upbound Marketplace](https://marketplace.upbound.io/configurations/upbound/platform-ref-aws/):

```console
up ctp configuration install xpkg.upbound.io/upbound/platform-ref-aws:v2.1.0
```

The Marketplace lists the latest version. This README describes the `main` branch, which can
be ahead of it.

### Development Workflow

This platform uses **Upbound DevEx** for modern development:

```console
# Build the project and compile the embedded Go function
up project build

# Run composition tests
up test run tests/*

# Render the composition with an example
up composition render apis/clusters/composition.yaml examples/cluster-xr.yaml --xrd=apis/clusters/definition.yaml
```

## Using the Platform

The [examples](examples/) create everything in the namespace `default`. If you use another
one, keep the `ProviderConfig`, the `Cluster` and its databases and apps together in it.

### Configure the AWS credentials

The AWS resources of a `Cluster` and a `SQLInstance` use the `ProviderConfig` that their
`spec.parameters.providerConfigName` names, `default` if it isn't set. Create it before the first
`Cluster`. The one in the examples takes the credentials from the key `credentials` of the Secret
`aws-creds`:

```console
# aws-credentials.txt has the format of an AWS credentials file, with a [default] profile
kubectl create secret generic aws-creds -n default --from-file=credentials=./aws-credentials.txt

kubectl apply -f examples/aws-default-provider.yaml
```

The providers read the Secret from the namespace of the `ProviderConfig`, even if its
`secretRef.namespace` names another one.

### Create a cluster

Before you apply the example, point `spec.parameters.gitops.git` at your own Git repository
(`url`, `ref.name`, `path`). Flux applies the directory `path` to the new EKS cluster, and the
`Cluster` becomes ready only once that has worked. The EKS cluster has no Crossplane, so the
directory must hold plain Kubernetes manifests only. `./tests/fixtures/flux-sync` in this
repository is a minimal one.

```console
# Create a cluster with networking, AWS Load Balancer Controller, observability, and GitOps
kubectl apply -f examples/cluster-xr.yaml
```

- `spec.parameters.id` is what other objects refer to. The names of the composed resources start
  with it, and it is the name of the Helm and the Kubernetes `ProviderConfig` for the EKS cluster.
  The `Cluster`'s own name can be a different one, and the `Cluster` needs no labels.
- `spec.parameters.region` can be any AWS region. The network gets a public and a private subnet
  in each of two availability zones: `a` and `b` of the region, or `a` and `c` in `us-west-1` and
  `ap-northeast-1`.
- The status has what the platform generated: `status.clusterName`, the name of the EKS cluster
  in AWS; `status.subnetIds`; and `status.oidcProvider`, the URL of the cluster's OIDC issuer.

### Add a database and an application

```console
# Create a MariaDB database (after the cluster is ready)
kubectl apply -f examples/mariadb-xr.yaml

# Or a PostgreSQL database; the file also has the Secret with its password, change it first
kubectl apply -f examples/postgres-xr.yaml

# Deploy a sample application, Ghost, that uses the MariaDB database
kubectl apply -f examples/app-xr.yaml
```

- A `SQLInstance` joins the network of the `Cluster` whose `id` is in its
  `spec.parameters.networkRef.id`. It writes its connection details to the Secret
  `<SQLInstance name>-sql` in its namespace.
- An `App` runs in the `Cluster` whose `id` is its `spec.parameters.providerConfigName`. It takes
  the database's host, user and password from the Secret that
  `spec.parameters.passwordSecretRef.name` names.
- With the label `platform.upbound.io/deletion-ordering: enabled` on an `App`, its Helm release is
  uninstalled before the AWS Load Balancer Controller and the EKS cluster are deleted. The
  controller can then still remove the load balancer that it created for the app; one that is left
  behind blocks the deletion of the VPC. The label doesn't delete the `App`: delete it together
  with the `Cluster`.

### Monitor the deployment

```console
# The clusters with their ID, region, Kubernetes version and EKS cluster name
kubectl get clusters.aws.platformref.upbound.io -n default

# All XRs and managed resources
kubectl get composite,managed -n default
```

You can also use the Crossplane CLI for detailed status:

```console
crossplane beta trace cluster.aws.platformref.upbound.io/platform-ref-aws -n default
```

## Development

### Testing

```console
# Run composition tests
up test run tests/*

# Run end-to-end tests
up test run tests/* --e2e
```

### Building and Publishing

```console
# Build the project
up project build

# Run it on a local development control plane
up project run --local
```

For publishing to the marketplace, see the [Upbound documentation](https://docs.upbound.io/devex/).

## Platform Features

This reference platform includes several key features:

### AWS Load Balancer Controller Integration
- Automatic AWS Load Balancer Controller deployment
- VPC ID propagation to avoid EC2 metadata discovery
- Proper webhook management to prevent race conditions

### Intelligent Resource Ordering
- Network resources created first
- EKS cluster provisioned after networking
- Load Balancer Controller deployed after EKS is ready
- Flux and Observability components deployed after Load Balancer Controller to avoid webhook conflicts

### Enhanced Resilience
- Flux deployments with extended timeouts (30 minutes) and rollback limits (15 attempts)
- Conditional resource creation based on readiness status
- Proper usage dependencies for deletion ordering

### Cross-Platform Compatibility
- Compatible with both UXP and standard Crossplane installations, v2.1 or later
- Independent of the namespace that Crossplane runs in

## Next Steps

- Explore the [examples](examples/) directory for usage patterns
- Check out the [Upbound DevEx documentation](https://docs.upbound.io/devex/) for advanced features
- Join the [Crossplane Slack](https://slack.crossplane.io) community