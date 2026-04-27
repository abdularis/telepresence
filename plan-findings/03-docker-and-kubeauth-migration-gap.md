# 03. Docker and kubeauth Migration Gap

- Severity: HIGH
- Status: decided

## Finding

The plan does not fully cover Docker daemon mode and kubeauth bootstrap flows.

## Why it matters

These flows currently patch/create kubeconfig and run kubeauth service, which conflicts with removing kubeconfig dependency.

## Evidence

- [pkg/client/docker/daemon.go](../pkg/client/docker/daemon.go)
- [pkg/client/docker/kubeauth/cmd.go](../pkg/client/docker/kubeauth/cmd.go)
- [pkg/client/cli/connect/connector.go](../pkg/client/cli/connect/connector.go)

## Decision needed

1. Keep Docker mode with new non-k8s bootstrap, or
2. Mark Docker mode unsupported in this architecture.

## Decision

- Mark Docker daemon mode unsupported for this migration.
- Fail fast for Docker connect path with a clear not-implemented/unsupported message.
- Decommission kubeauth bootstrap path from client-side direct-mode runtime.

## Exit criteria

- Docker mode explicitly marked unsupported in the main plan.
- kubeauth lifecycle marked for disable/removal in direct mode.
