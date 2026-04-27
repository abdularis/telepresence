# 05. Session Status Check Redesign Gap

- Severity: HIGH
- Status: decided

## Finding

`CheckStatus`/`UpdateStatus` still parse daemon kubeconfig and compare cluster flags/context/server.

## Why it matters

This preserves kubeconfig dependency in normal reconnect/update flows.

## Evidence

- [pkg/client/userd/trafficmgr/session.go](../pkg/client/userd/trafficmgr/session.go)
- [pkg/client/k8s/config.go](../pkg/client/k8s/config.go)

## Decision needed

Redefine session compatibility rules around direct manager inputs only.

## Decision

- Redefine `CheckStatus`/`UpdateStatus` compatibility to compare only direct-mode fields:
	- manager-address
	- explicit namespace set
	- connection-name
	- containerized mode flag
- Remove kubeconfig/context/server/cluster-flag comparisons from compatibility logic.
- Restart required when any direct-mode identity or routing-affecting field changes.

## Exit criteria

- New compatibility matrix documented.
- Restart-required conditions updated for direct mode.
