/*
Copyright © 2026 SUSE LLC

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

package testenv

import (
	"context"
	"fmt"
	"strings"

	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/util/version"

	turtlesframework "github.com/rancher/turtles/test/framework"
)

type kubernetesLatestPatchInput struct {
	// ScriptPath is the path to scripts/kubernetes-latest-patch.sh.
	ScriptPath string `env:"KUBERNETES_LATEST_PATCH_SCRIPT_PATH,expand" envDefault:"${ROOT_DIR}/scripts/kubernetes-latest-patch.sh"`
}

// KubernetesLatestPatch returns the latest patch of a Kubernetes minor, e.g. v1.37 returns v1.37.4.
// A full version, e.g. v1.37.2, is returned as it is. It uses scripts/kubernetes-latest-patch.sh.
func KubernetesLatestPatch(ctx context.Context, kubernetesVersion string) string {
	input := kubernetesLatestPatchInput{}
	Expect(turtlesframework.Parse(&input)).To(Succeed(), "Failed to parse environment variables")
	Expect(input.ScriptPath).To(BeAnExistingFile(), "KUBERNETES_LATEST_PATCH_SCRIPT_PATH must point to scripts/kubernetes-latest-patch.sh")

	result := turtlesframework.RunCommand(ctx, turtlesframework.RunCommandInput{
		Command: input.ScriptPath,
		Args:    []string{kubernetesVersion},
	})
	Expect(result.Error).NotTo(HaveOccurred(), "Failed to get the latest patch of Kubernetes %s. Stderr: %s", kubernetesVersion, result.Stderr)
	Expect(result.ExitCode).To(Equal(0), "Failed to get the latest patch of Kubernetes %s. Stderr: %s", kubernetesVersion, result.Stderr)

	return strings.TrimSpace(string(result.Stdout))
}

// PreviousKubernetesMinor returns the minor before the given Kubernetes version, e.g. v1.37 or v1.37.4 return v1.36.
func PreviousKubernetesMinor(kubernetesVersion string) string {
	v, err := version.ParseGeneric(kubernetesVersion)
	Expect(err).NotTo(HaveOccurred(), "Failed to parse Kubernetes version %q", kubernetesVersion)
	Expect(v.Minor()).To(BeNumerically(">", 0), "Kubernetes version %q has no previous minor", kubernetesVersion)

	return fmt.Sprintf("v%d.%d", v.Major(), v.Minor()-1)
}
