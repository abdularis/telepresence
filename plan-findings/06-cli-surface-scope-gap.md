# 06. CLI Surface Scope Gap

- Severity: HIGH
- Status: decided

## Finding

Multiple CLI commands remain kubeconfig/Kubernetes API dependent but are not listed in the main migration plan.

## Why it matters

Requirement targets CLI as a whole, not only connect/intercept paths.

## Evidence

- [pkg/client/cli/cmd/list_contexts.go](../pkg/client/cli/cmd/list_contexts.go)
- [pkg/client/cli/cmd/list_namespaces.go](../pkg/client/cli/cmd/list_namespaces.go)
- [pkg/client/cli/cmd/config.go](../pkg/client/cli/cmd/config.go)
- [pkg/client/cli/cmd/telepresence.go](../pkg/client/cli/cmd/telepresence.go)
- [pkg/client/cli/cmd/genyaml.go](../pkg/client/cli/cmd/genyaml.go)

## Decision needed

Create command-by-command disposition table: keep, redesign, deprecate, or not-implemented.

## Decision

- For this migration, commands that require kubeconfig/Kubernetes API are changed to fail fast with not-implemented:
	- `telepresence list-contexts`
	- `telepresence list-namespaces`
	- kubeconfig-dependent portions of `telepresence config`
	- `telepresence genyaml`
- Keep direct-mode-safe commands (connect/disconnect/status/intercept core flow) and remove hidden kube lookups.

## Exit criteria

- CLI disposition table added to main plan.
- User-visible behavior for each impacted command documented.
