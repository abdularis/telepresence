# 01. Manager Direct Connect Security

- Severity: CRITICAL
- Status: decided

## Finding

The plan introduces direct `host:port` manager connectivity but does not define transport security and identity verification.

## Why it matters

Current manager connection is effectively protected by Kubernetes port-forward boundaries. Moving to direct dial changes the threat model.

## Evidence

- [pkg/client/k8s/connect.go](../pkg/client/k8s/connect.go)

## Decision needed

1. TLS mode and certificate source.
2. Server identity validation policy.
3. Credential distribution/rotation model.
4. Failure behavior when trust cannot be established.

## Decision

- Keep direct manager connectivity simple for this migration: users manually establish `kubectl port-forward` and provide the forwarded `host:port` as manager address.
- Do not introduce new client-side TLS/certificate distribution work in this plan.
- Treat secure transport and identity verification as inherited from the user's Kubernetes-authenticated `kubectl port-forward` workflow.
- If manager address is unreachable, return existing connect/dial failure.

## Exit criteria

- Main plan documents manual `kubectl port-forward` assumption and deferred TLS redesign.
