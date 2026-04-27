# 04. Daemon Identity Model Gap

- Severity: HIGH
- Status: decided

## Finding

Daemon identity and cache/session naming are keyed by kube context and namespace.

## Why it matters

Removing kubeconfig without replacing identity construction will break daemon discovery and reconnect behavior.

## Evidence

- [pkg/client/cli/connect/connector.go](../pkg/client/cli/connect/connector.go)
- [pkg/client/cli/daemon/identifier.go](../pkg/client/cli/daemon/identifier.go)
- [pkg/client/userd/daemon/grpc.go](../pkg/client/userd/daemon/grpc.go)

## Decision needed

Define new identity key (example: manager-address + connection-name + namespace + containerized flag).

## Decision

- Adopt identity key: `manager-address + connection-name + namespace + containerized-flag`.
- Keep namespace in identity to preserve multi-namespace connection separation semantics.
- Add compatibility behavior: if old kubecontext-based cache entries are found, ignore for direct mode and create new identity records.

## Exit criteria

- New identity rules documented.
- Backward-compatibility behavior for existing cache files defined.
