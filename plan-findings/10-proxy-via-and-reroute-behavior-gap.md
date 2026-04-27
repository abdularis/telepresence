# 10. Proxy-via and Reroute Behavior Gap

- Severity: MEDIUM
- Status: decided

## Finding

Proxy-via and symbolic port resolution behavior is not fully specified after Kubernetes API removal.

## Why it matters

These flows currently rely on Kubernetes-backed resolution and/or agent discovery behavior.

## Evidence

- [pkg/client/rootd/session.go](../pkg/client/rootd/session.go)
- [pkg/client/portforward/resolve.go](../pkg/client/portforward/resolve.go)

## Decision needed

1. Final behavior for `--proxy-via`.
2. Final behavior for symbolic host/port remote reroute inputs.
3. Error messages and migration guidance.

## Decision

- `--proxy-via` is not implemented in direct mode (because it relies on agent pod access/discovery paths tied to Kubernetes API).
- Symbolic host/port remote reroute inputs that require Kubernetes service resolution are not implemented.
- Require concrete IP:port (or already-resolved endpoint) inputs for reroute paths in direct mode.
- Provide migration guidance to replace symbolic service names with explicit routable endpoints.

## Exit criteria

- Behavior matrix and compatibility notes added to main plan.
