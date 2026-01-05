#!/usr/bin/env bash

set -o errexit -o nounset -o pipefail

# Clone github.com/kubernetes/code-generator v0.34.1
KUBE_CODEGEN_ROOT="$(mktemp -d)"
trap 'rm -rf "${KUBE_CODEGEN_ROOT}"' EXIT
git clone --depth 1 --branch v0.34.1 \
  https://github.com/kubernetes/code-generator.git \
  "${KUBE_CODEGEN_ROOT}"

# Put installed binaries on PATH
export GOBIN="$HOME/go/bin"
export PATH="$GOBIN:$PATH"

# pin code-generator version
export CODEGEN_VERSION_SPEC="@v0.34.1"

# Load the functions (defines kube::codegen::gen_client)
# NOTE: path is KUBE_CODEGEN_ROOT + the script file
source "${KUBE_CODEGEN_ROOT}/kube_codegen.sh"

# Make sure we're in a Go module (so go list -m works)
MOD="$(go list -m)"

# Run codegen
kube::codegen::gen_client \
  --with-applyconfig \
  --with-watch \
  --boilerplate ./hack/boilerplate.go.txt \
  --output-dir . \
  --output-pkg "${MOD}" \
  ./apis
