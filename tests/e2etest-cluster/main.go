// Package main generates the E2ETest for Cluster: apply a Cluster, a SQLInstance in its network and an App that runs in the
// cluster on that database, wait for all three to be Ready, delete everything. The ProviderConfig authenticates by web
// identity; the output holds no secret.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	pkgv1 "dev.upbound.io/models/io/crossplane/pkg/v1"
	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	awsv1beta1 "dev.upbound.io/models/io/upbound/m/aws/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
	platformv1alpha1 "dev.upbound.io/models/io/upbound/platform/v1alpha1"
	platformrefawsv1alpha1 "dev.upbound.io/models/io/upbound/platformref/aws/v1alpha1"
)

const (
	// The name and the id of the Cluster. The test's cloud resources are named and tagged after it and after the names of the
	// other two XRs, so cleaning up after an aborted run relies on them.
	clusterID      = "test-cluster-e2e"
	databaseName   = "test-cluster-e2e-db-mariadb"
	appName        = "test-cluster-e2e-ghost"
	namespace      = "default"
	region         = "eu-central-1"
	providerConfig = "default"
)

func main() {
	manifests := resourcesToItems[metav1alpha1.E2ETestSpecManifestsItem](
		cluster(),
		database(),
		app(),
	)
	initResources := resourcesToItems[metav1alpha1.E2ETestSpecInitResourcesItem](
		awsProviderFamily(),
	)
	extraResources := resourcesToItems[metav1alpha1.E2ETestSpecExtraResourcesItem](
		awsProviderConfig(),
	)
	test := metav1alpha1.E2ETest{
		APIVersion: ptr.To(metav1alpha1.E2ETestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.E2ETestKindE2ETest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("e2etest-cluster")},
		Spec: &metav1alpha1.E2ETestSpec{
			Crossplane: &metav1alpha1.E2ETestSpecCrossplane{
				AutoUpgrade: &metav1alpha1.E2ETestSpecCrossplaneAutoUpgrade{
					Channel: ptr.To(metav1alpha1.E2ETestSpecCrossplaneAutoUpgradeChannelNone),
				},
				State:   ptr.To(metav1alpha1.E2ETestSpecCrossplaneStateRunning),
				Version: ptr.To("2.5.0-up.2"),
			},
			DefaultConditions:     &[]string{"Ready"}, // condition types, never expressions
			Manifests:             &manifests,
			InitResources:         &initResources,
			ExtraResources:        &extraResources,
			SetupTimeoutSeconds:   ptr.To(600),
			TimeoutSeconds:        ptr.To(4500), // an EKS cluster and what runs on it, and a database
			CleanupTimeoutSeconds: ptr.To(600),
			SkipDelete:            ptr.To(false),
		},
	}
	out, err := yaml.Marshal(map[string]any{"items": []any{test}})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// deletionOrdering is the label by which Usages find what has to outlive, or to go before, another resource.
func deletionOrdering() *map[string]string {
	return &map[string]string{"platform.upbound.io/deletion-ordering": "enabled"}
}

func cluster() platformrefawsv1alpha1.Cluster {
	return platformrefawsv1alpha1.Cluster{
		APIVersion: ptr.To(platformrefawsv1alpha1.ClusterAPIVersionawsPlatformrefUpboundIoV1Alpha1),
		Kind:       ptr.To(platformrefawsv1alpha1.ClusterKindCluster),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(clusterID), Namespace: ptr.To(namespace), Labels: deletionOrdering()},
		Spec: &platformrefawsv1alpha1.ClusterSpec{
			Parameters: &platformrefawsv1alpha1.ClusterSpecParameters{
				ID:                 ptr.To(clusterID),
				Region:             ptr.To(region),
				Version:            ptr.To(platformrefawsv1alpha1.ClusterSpecParametersVersion133),
				ManagementPolicies: &[]platformrefawsv1alpha1.ClusterSpecParametersManagementPoliciesItem{"*"},
				ProviderConfigName: ptr.To(providerConfig),
				Nodes: &platformrefawsv1alpha1.ClusterSpecParametersNodes{
					Count:        ptr.To(3), // one node is too few for the load balancer controller and the other charts
					InstanceType: ptr.To("t3.small"),
				},
				Operators: &platformrefawsv1alpha1.ClusterSpecParametersOperators{
					Flux:       &platformrefawsv1alpha1.ClusterSpecParametersOperatorsFlux{Version: ptr.To("2.16.4")},
					FluxSync:   &platformrefawsv1alpha1.ClusterSpecParametersOperatorsFluxSync{Version: ptr.To("1.13.4")},
					Prometheus: &platformrefawsv1alpha1.ClusterSpecParametersOperatorsPrometheus{Version: ptr.To("76.3.0")},
				},
				Gitops: &platformrefawsv1alpha1.ClusterSpecParametersGitops{
					// Plain Kubernetes objects: the EKS cluster has no Crossplane, and the sync Release waits for the
					// Kustomization to become Ready, so this proves Flux syncs.
					Git: &platformrefawsv1alpha1.ClusterSpecParametersGitopsGit{
						URL:      ptr.To("https://github.com/upbound/platform-ref-aws/"),
						Path:     ptr.To("./tests/fixtures/flux-sync"),
						Ref:      &platformrefawsv1alpha1.ClusterSpecParametersGitopsGitRef{Name: ptr.To("refs/heads/main")},
						Interval: ptr.To("5m0s"),
						Timeout:  ptr.To("60s"),
					},
				},
			},
		},
	}
}

// database is a MariaDB in the Cluster's network.
func database() platformawsv1alpha1.SQLInstance {
	return platformawsv1alpha1.SQLInstance{
		APIVersion: ptr.To(platformawsv1alpha1.SQLInstanceAPIVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.SQLInstanceKindSQLInstance),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(databaseName), Namespace: ptr.To(namespace)},
		Spec: &platformawsv1alpha1.SQLInstanceSpec{
			Parameters: &platformawsv1alpha1.SQLInstanceSpecParameters{
				Region:               ptr.To(region),
				Engine:               ptr.To(platformawsv1alpha1.SQLInstanceSpecParametersEnginemariadb),
				EngineVersion:        ptr.To("10.11.14"),
				StorageGB:            ptr.To(5),
				AutoGeneratePassword: ptr.To(true),
				PasswordSecretRef: &platformawsv1alpha1.SQLInstanceSpecParametersPasswordSecretRef{
					Name: ptr.To("mariadbsecret"),
					Key:  ptr.To("password"),
				},
				NetworkRef:         &platformawsv1alpha1.SQLInstanceSpecParametersNetworkRef{ID: ptr.To(clusterID)},
				ProviderConfigName: ptr.To(providerConfig),
			},
		},
	}
}

// app is a Ghost blog behind an Application Load Balancer. Its label keeps the cluster and the load balancer controller until
// its Helm release is uninstalled.
func app() platformv1alpha1.App {
	return platformv1alpha1.App{
		APIVersion: ptr.To(platformv1alpha1.AppAPIVersionplatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformv1alpha1.AppKindApp),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(appName), Namespace: ptr.To(namespace), Labels: deletionOrdering()},
		Spec: &platformv1alpha1.AppSpec{
			Parameters: &platformv1alpha1.AppSpecParameters{
				ProviderConfigName: ptr.To(clusterID), // the Cluster's EKS creates it, named after the id
				Helm: &platformv1alpha1.AppSpecParametersHelm{
					Chart: &platformv1alpha1.AppSpecParametersHelmChart{
						Name:    ptr.To("ghost"),
						Repo:    ptr.To("https://charts.bitnami.com/bitnami"),
						Version: ptr.To("21.1.18"),
					},
					Values: &platformv1alpha1.AppSpecParametersHelmValues{
						"ingress": map[string]any{
							"enabled":          true,
							"ingressClassName": "alb",
							"annotations": map[string]any{
								"alb.ingress.kubernetes.io/scheme":      "internet-facing",
								"alb.ingress.kubernetes.io/target-type": "ip",
							},
						},
						"service": map[string]any{"type": "ClusterIP"},
					},
					Wait: ptr.To(false),
				},
				PasswordSecretRef: &platformv1alpha1.AppSpecParametersPasswordSecretRef{
					Name:      ptr.To(databaseName + "-sql"), // the SQLInstance writes it
					Namespace: ptr.To(namespace),
				},
			},
		},
	}
}

// awsProviderFamily is installed before the package: a workaround for the RBAC of the ProviderConfig.
func awsProviderFamily() pkgv1.Provider {
	return pkgv1.Provider{
		APIVersion: ptr.To(pkgv1.ProviderAPIVersionpkgCrossplaneIoV1),
		Kind:       ptr.To(pkgv1.ProviderKindProvider),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("upbound-provider-family-aws")},
		Spec: &pkgv1.ProviderSpec{
			Package:                     ptr.To("xpkg.upbound.io/upbound/provider-family-aws:v2.11.0"),
			PackagePullPolicy:           ptr.To("IfNotPresent"),
			RevisionActivationPolicy:    ptr.To("Automatic"),
			RevisionHistoryLimit:        ptr.To[int64](1),
			IgnoreCrossplaneConstraints: ptr.To(false),
			SkipDependencyResolution:    ptr.To(false),
		},
	}
}

// awsProviderConfig authenticates the providers with the e2e role, by web identity.
func awsProviderConfig() awsv1beta1.ProviderConfig {
	return awsv1beta1.ProviderConfig{
		APIVersion: ptr.To(awsv1beta1.ProviderConfigAPIVersionawsMUpboundIoV1Beta1),
		Kind:       ptr.To(awsv1beta1.ProviderConfigKindProviderConfig),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(providerConfig), Namespace: ptr.To(namespace)},
		Spec: &awsv1beta1.ProviderConfigSpec{
			Credentials: &awsv1beta1.ProviderConfigSpecCredentials{
				Source: ptr.To(awsv1beta1.ProviderConfigSpecCredentialsSourceUpbound),
				Upbound: &awsv1beta1.ProviderConfigSpecCredentialsUpbound{
					WebIdentity: &awsv1beta1.ProviderConfigSpecCredentialsUpboundWebIdentity{
						RoleARN: ptr.To("arn:aws:iam::609897127049:role/solutions-e2e-provider-aws"),
					},
				},
			},
		},
	}
}

func resourcesToItems[T any](resources ...any) []T {
	items := make([]T, 0, len(resources))
	for _, r := range resources {
		var item T
		bs, err := json.Marshal(r)
		if err == nil {
			err = json.Unmarshal(bs, &item)
		}
		if err != nil {
			panic(fmt.Sprintf("converting item: %v", err))
		}
		items = append(items, item)
	}
	return items
}
