# 02. Agent Connectivity Still Kubernetes-Dependent

- Severity: CRITICAL
- Status: decided

## Finding

Agent connectivity in root daemon still relies on Kubernetes API based pod access paths.

## Why it matters

Even if traffic-manager uses direct address, this path keeps kubeconfig/Kubernetes API dependency alive.

## Evidence

- [pkg/client/rootd/session.go](../pkg/client/rootd/session.go)
- [pkg/client/agentpf/clients.go](../pkg/client/agentpf/clients.go)

## Decision needed

1. Disable `cluster.agentPortForward` and related features, or
2. Redesign agent connectivity to manager-only transport.

## Decision

- Disable `cluster.agentPortForward` by default and do not use direct client->agent port-forwards in direct-manager mode.
- Keep traffic flow through traffic-manager (extra hop accepted for now).
- Treat `waitForAgentIP` and `--proxy-via` as unavailable in this architecture unless reimplemented without Kubernetes API.

## Exit criteria

- Chosen strategy documented.
- Main plan includes explicit impact list (`waitForAgentIP`, proxy-via, intercept runtime behavior).
