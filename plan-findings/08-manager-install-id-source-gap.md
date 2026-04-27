# 08. Manager Install ID Source Gap

- Severity: MEDIUM
- Status: decided

## Finding

Status payload still derives manager install ID via local Kubernetes namespace lookup.

## Why it matters

This creates hidden runtime k8s dependency even after direct manager dialing.

## Evidence

- [pkg/client/k8s/cluster.go](../pkg/client/k8s/cluster.go)
- [pkg/client/userd/trafficmgr/session.go](../pkg/client/userd/trafficmgr/session.go)

## Decision needed

Define manager install ID source in direct mode (manager RPC/session metadata vs local lookup).

## Decision

- Source `ConnectInfo.ManagerInstallId` from traffic-manager RPC/session metadata.
- Remove local Kubernetes namespace lookup for manager install ID in direct mode.

## Exit criteria

- `ConnectInfo.ManagerInstallId` source documented without local k8s calls.
