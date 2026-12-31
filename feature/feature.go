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

package feature

import (
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/component-base/featuregate"
)

const (
	// AgentTLSMode if enabled Turtles will use the agent-tls-mode setting to determine
	// CA cert trust mode for importing clusters.
	AgentTLSMode featuregate.Feature = "agent-tls-mode"

	// UIPlugin if enabled Turtles will install and manage UIPlugin resource for CAPI UI.
	// Deprecated: the UI plugin has been discontinued and the feature gate will soon be removed.
	// NOTE: this is kept to prevent breaking helm upgrades without a deprecation notice.
	UIPlugin featuregate.Feature = "ui-plugin"

	// NoCertManager if enabled Turtles will remove cert-manager, including Certificate and Issuer.
	NoCertManager featuregate.Feature = "no-cert-manager"

	// UseRancherDefaultRegistry if enabled Turtles will use the Rancher default registry for pulling provider images.
	UseRancherDefaultRegistry featuregate.Feature = "use-rancher-default-registry"

	// RancherCCTranslation if enabled Turtles will translate Rancher AWS Cloud Credentials
	// into CAPI-specific static identity objects (`AWSClusterStaticIdentity`).
	// NOTE: currently this feature is only available for CAPA and `AWSClusterStaticIdentity`.
	RancherCCTranslation featuregate.Feature = "rancher-credential-translation"

	// FleetIntegration if enabled Turtles will integrate with the Rancher managed Fleet resources,
	// by propagating CAPI metadata and adding support for CAPI ClusterClasses.
	FleetIntegration featuregate.Feature = "fleet-integration"
)

func init() {
	utilruntime.Must(MutableGates.Add(DefaultGates))
}

// DefaultGates are the default settings for Turtles feature gates.
var DefaultGates = map[featuregate.Feature]featuregate.FeatureSpec{
	AgentTLSMode:         {Default: true, PreRelease: featuregate.Beta},
	NoCertManager:        {Default: true, PreRelease: featuregate.Beta},
	RancherCCTranslation: {Default: true, PreRelease: featuregate.Beta},
	// NOTE: set to be removed in a future release, after having been marked as deprecated.
	// It currently does nothing, but doesn't fail if provided.
	UIPlugin:                  {Default: false, PreRelease: featuregate.Deprecated},
	UseRancherDefaultRegistry: {Default: true, PreRelease: featuregate.Beta},
	FleetIntegration:          {Default: true, PreRelease: featuregate.Beta},
}
