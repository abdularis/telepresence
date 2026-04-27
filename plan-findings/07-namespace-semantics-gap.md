# 07. Namespace Semantics Gap

- Severity: HIGH
- Status: decided

## Finding

The plan does not fully define namespace source-of-truth after kubeconfig removal.

## Why it matters

Traffic-manager session registration and workload scoping require consistent namespace semantics.

## Evidence

- [pkg/client/userd/trafficmgr/session.go](../pkg/client/userd/trafficmgr/session.go)
- [cmd/traffic/cmd/manager/service.go](../cmd/traffic/cmd/manager/service.go)

## Decision needed

1. Required/optional namespace input on connect.
2. Default namespace behavior in direct mode.
3. Validation and error semantics when namespace is not managed.

## Decision

- Namespace input is provided explicitly via CLI connect parameters as needed.
- If omitted, use a deterministic default namespace agreed in CLI UX (for example `default`) without kubeconfig lookup.
- Namespace list is static for a session; attempts to use workloads outside managed namespaces return clear validation errors.

## Exit criteria

- Namespace contract documented in connector API and CLI UX section.
