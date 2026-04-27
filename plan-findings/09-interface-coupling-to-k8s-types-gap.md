# 09. Interface Coupling to Kubernetes Types Gap

- Severity: MEDIUM
- Status: decided

## Finding

User daemon session interfaces still expose `client-go` and kubeconfig-centric types.

## Why it matters

This makes direct-mode refactor harder and leaks removed architecture concepts into core interfaces.

## Evidence

- [pkg/client/userd/session.go](../pkg/client/userd/session.go)

## Decision needed

Define direct-mode session interface contract and compatibility adapter strategy.

## Decision

- Introduce a minimal direct-mode session interface that excludes `client-go` and kubeconfig-centric types.
- Use a temporary compatibility adapter layer where needed to reduce churn during migration.
- Remove adapter and legacy methods in cleanup phase once all call sites are migrated.

## Exit criteria

- Interface migration plan documented (including temporary adapter layer if needed).
