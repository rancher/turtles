#!/usr/bin/env bash

# Copyright © 2026 SUSE LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Prints the latest patch of a Kubernetes minor version.
#
#   kubernetes-latest-patch.sh v1.37      prints the latest v1.37 patch, e.g. v1.37.4
#   kubernetes-latest-patch.sh v1.37.2    prints v1.37.2 (a full version is printed as it is)
#
# The latest patch of each minor is published at https://dl.k8s.io/release/stable-<minor>.txt

set -euo pipefail

version="${1:-}"
K8S_RELEASE_URL="${K8S_RELEASE_URL:-https://dl.k8s.io/release}"

if [[ "${version}" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "${version}"
elif [[ "${version}" =~ ^v[0-9]+\.[0-9]+$ ]]; then
    url="${K8S_RELEASE_URL}/stable-${version#v}.txt"
    if ! latest="$(curl -sSfL --retry 3 "${url}")"; then
        echo "ERROR: could not get the latest patch of Kubernetes ${version} from ${url}" >&2
        exit 1
    fi
    echo "${latest}"
else
    echo "ERROR: expected a Kubernetes version like v1.37 or v1.37.2, got \"${version}\"" >&2
    exit 1
fi
