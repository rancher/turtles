//go:build e2e
// +build e2e

/*
Copyright © 2023 - 2024 SUSE LLC

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package e2e

import (
	_ "embed"
)

var (
	//go:embed data/capi-operator/capa-identity-secret.yaml
	AWSIdentitySecret []byte

	//go:embed data/capi-operator/capz-identity-secret.yaml
	AzureIdentitySecret []byte

	//go:embed data/capi-operator/capg-variables.yaml
	GCPProviderSecret []byte

	//go:embed data/capi-operator/capv-identity-secret.yaml
	VSphereProviderSecret []byte

	//go:embed data/rancher/ingress.yaml
	IngressConfig []byte

	//go:embed data/rancher/system-store-setting-patch.yaml
	SystemStoreSettingPatch []byte

	//go:embed data/rancher/rancher-service-patch.yaml
	RancherServicePatch []byte

	//go:embed data/rancher/ingress-class-patch.yaml
	IngressClassPatch []byte

	//go:embed data/rancher/rancher-setting-patch.yaml
	RancherSettingPatch []byte

	//go:embed data/rancher/traefik-ingress.yaml
	TraefikIngress []byte

	//go:embed data/rancher/traefik-ingress-lb.yaml
	TraefikIngressLoadBalancer []byte

	//go:embed data/rancher/azure-rke-config.yaml
	V2ProvAzureRkeConfig []byte

	//go:embed data/rancher/azure-cluster.yaml
	V2ProvAzureCluster []byte

	//go:embed data/cluster-templates/docker-kubeadm-topology.yaml
	CAPIDockerKubeadmTopology []byte

	//go:embed data/cluster-templates/docker-rke2-topology.yaml
	CAPIDockerRKE2Topology []byte

	//go:embed data/cluster-templates/docker-k3s-topology.yaml
	CAPIDockerK3sTopology []byte

	//go:embed data/cluster-templates/aws-eks-topology.yaml
	CAPIAwsEKSTopology []byte

	//go:embed data/cluster-templates/aws-ec2-rke2-topology.yaml
	CAPIAwsEC2RKE2Topology []byte

	//go:embed data/cluster-templates/aws-kubeadm-topology.yaml
	CAPIAwsKubeadmTopology []byte

	//go:embed data/cluster-templates/gcp-gke-topology.yaml
	CAPIGCPGKETopology []byte

	//go:embed data/cluster-templates/gcp-kubeadm-topology.yaml
	CAPIGCPKubeadmTopology []byte

	//go:embed data/cluster-templates/gcp-rke2-topology.yaml
	CAPIGCPRKE2Topology []byte

	//go:embed data/cluster-templates/azure-aks-topology.yaml
	CAPIAzureAKSTopology []byte

	//go:embed data/cluster-templates/azure-rke2-topology.yaml
	CAPIAzureRKE2Topology []byte

	//go:embed data/cluster-templates/azure-kubeadm-topology.yaml
	CAPIAzureKubeadmTopology []byte

	//go:embed data/cluster-templates/vsphere-kubeadm-topology.yaml
	CAPIvSphereKubeadmTopology []byte

	//go:embed data/cluster-templates/vsphere-rke2-topology.yaml
	CAPIvSphereRKE2Topology []byte

	// Downstream test manifests

	//go:embed data/applications/calico.yaml
	CalicoManifest []byte

	//go:embed data/applications/csi-aws-ebs.yaml
	CSIAWSEBSManifest []byte

	//go:embed data/applications/cloud-provider-gcp.yaml
	CloudProviderGCPManifest []byte

	//go:embed data/applications/cloud-provider-azure.yaml
	CloudProviderAzureManifest []byte

	//go:embed data/applications/cloud-provider-vsphere.yaml
	CloudProvidervSphereManifest []byte

	//go:embed data/applications/csi-vsphere.yaml
	CSIvSphereManifest []byte

	//go:embed data/applications/cloud-provider-aws.yaml
	CloudProviderAWSManifest []byte

	// CAPIProvider test data

	//go:embed data/test-providers/capv-provider-no-ver.yaml
	CAPVProviderNoVersion []byte

	//go:embed data/test-providers/unknown-provider.yaml
	UnknownProvider []byte

	//go:embed data/test-providers/clusterctlconfig.yaml
	ClusterctlConfigInitial []byte

	//go:embed data/test-providers/clusterctlconfig-updated.yaml
	ClusterctlConfigUpdated []byte

	//go:embed data/test-providers/dummy-vsphere-template.yaml
	CAPVDummyMachineTemplate []byte

	// Extra Environment

	//go:embed data/gitea/ingress.yaml
	GiteaIngress []byte

	//go:embed data/gitea/values.yaml
	GiteaValues []byte

	//go:embed data/etcd/test-nodeport.yaml
	ETCDTestNodeport []byte
)

const (
	RancherTurtlesNamespace = "cattle-turtles-system"
	RancherNamespace        = "cattle-system"
)

type ManagementClusterEnvironmentType string

const (
	ManagementClusterEnvironmentEKS          ManagementClusterEnvironmentType = "eks"
	ManagementClusterEnvironmentIsolatedKind ManagementClusterEnvironmentType = "isolated-kind"
	ManagementClusterEnvironmentKind         ManagementClusterEnvironmentType = "kind"
	ManagementClusterEnvironmentInternalKind ManagementClusterEnvironmentType = "internal-kind"
)

const (
	KubernetesManagementVersionVar = "KUBERNETES_MANAGEMENT_VERSION"

	BootstrapClusterNameVar = "BOOTSTRAP_CLUSTER_NAME"

	RancherHostnameVar = "RANCHER_HOSTNAME"

	RancherStableRepoNameVar = "RANCHER_STABLE_REPO_NAME"
	RancherStablePathVar     = "RANCHER_STABLE_PATH"
	RancherStableURLVar      = "RANCHER_STABLE_URL"

	TurtlesProvidersStablePathVar = "TURTLES_PROVIDERS_STABLE_PATH"

	RancherCommunityStableRepoNameVar = "RANCHER_COMMUNITY_STABLE_REPO_NAME"
	RancherCommunityStablePathVar     = "RANCHER_COMMUNITY_STABLE_PATH"
	RancherCommunityStableURLVar      = "RANCHER_COMMUNITY_STABLE_URL"

	ArtifactsFolderVar     = "ARTIFACTS_FOLDER"
	UseExistingClusterVar  = "USE_EXISTING_CLUSTER"
	HelmBinaryPathVar      = "HELM_BINARY_PATH"
	SkipResourceCleanupVar = "SKIP_RESOURCE_CLEANUP"
	SkipDeletionTestVar    = "SKIP_DELETION_TEST"

	KubernetesManagementVersionChartUpgradeVar = "KUBERNETES_MANAGEMENT_VERSION_CHART_UPGRADE"
	KubernetesVersionChartUpgradeVar           = "KUBERNETES_VERSION_CHART_UPGRADE"

	RKE2V2ProvVersionVar  = "V2PROV_RKE2_KUBERNETES_VERSION"
	RKE2InPlaceUpdatesVar = "RKE2_IN_PLACE_UPDATES"
	RKE2VersionUpgradeVar = "RKE2_KUBERNETES_VERSION_UPGRADE"

	AzureSubIDVar        = "AZURE_SUBSCRIPTION_ID"
	AzureClientIDVar     = "AZURE_CLIENT_ID"
	AzureClientSecretVar = "AZURE_CLIENT_SECRET"

	ShortTestLabel           = "short"
	FullTestLabel            = "full"
	DontRunLabel             = "dontrun"
	VsphereTestLabel         = "vsphere"
	KubeadmTestLabel         = "kubeadm"
	Rke2TestLabel            = "rke2"
	K3sTestLabel             = "k3s"
	RancherManagedFleetLabel = "ranchermanagedfleet"

	GCPImageIDVar          = "GCP_IMAGE_ID"
	GCPImageIDFormattedVar = "GCP_IMAGE_ID_FORMATTED"
	GCPProjectIDVar        = "GCP_PROJECT"

	ClusterCIDRVar = "CLUSTER_CIDR"

	GCPCCMVersionVar = "GCP_CCM_VERSION"
)

const (
	CAPIVersion = "v1.14.4+turtles.7"
)

const (
	ProvidersChartName = "rancher-turtles-providers"
)
