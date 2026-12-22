#!/bin/sh
# Checks the grant's admission rules with the API server's CEL libraries and
# its binding policy with the kyverno CLI; needs kubectl, kyverno, go and the
# module cache or network. Add a case for each rule you change.
set -e
cd "$(dirname "$0")"
kubectl kustomize .. >/dev/null
go run . ../ceilings.yaml cases.yaml registry.test
go run . ../no-token.yaml cases-no-token.yaml registry.test
go run . ../policy.yaml cases-namespaces.yaml registry.test
go run . ../policy.yaml cases-claims-routes.yaml registry.test
go run . ../policy.yaml cases-datapack.yaml registry.test
go run . ../ceilings.yaml cases-namespace-labels.yaml registry.test
go run . ../policy.yaml cases-gates.yaml registry.test
go test -run TestGroups .
out=$(mktemp -d)
kyverno apply ../read-binding.yaml --resource read-binding-namespaces.yaml -o "$out" >/dev/null
cat "$out"/*.yaml | diff read-binding-want.yaml -
