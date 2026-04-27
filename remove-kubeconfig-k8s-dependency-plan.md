# Plan: Remove kubeconfig and Kubernetes API dependency from Telepresence client-side components

## Goal

Remove kubeconfig and direct Kubernetes API usage from:
- telepresence CLI
- user daemon
- root daemon

Target behavior:
- Client connects directly to traffic-manager using an explicit address.
- No k8s API calls from CLI/userd/rootd.
- Features depending on k8s API are removed or return a clear not-implemented message, per requirements.
- Manager endpoint is expected to be provided by user-operated `kubectl port-forward` for this migration.

No code implementation in this step. This document is a migration plan.

## Requirements mapping

1. Kubernetes usage inventory in a separate simple markdown file:
   - Done in [k8s-api-usage-inventory.md](k8s-api-usage-inventory.md).
2. Direct traffic-manager address support:
   - Introduce explicit manager address input and use direct gRPC dial path.
3. Remove cluster version check:
   - Delete/retire Kubernetes discovery checks.
4. Remove namespace watching:
   - Require explicit namespace list input from CLI args.
5. Remove gather logs from manager/agent:
   - Return not implemented.
6. Remove intercept command completion:
   - Disable k8s-backed completion paths.
7. Remove helm install feature:
   - Return not implemented for helm install/upgrade/uninstall commands.
8. Remove service resolution for also-proxy and symbolic remote resolution:
   - Return not implemented where Kubernetes service-to-port resolution is needed.

## High-level design changes

### A. Replace kubeconfig-centric connect model with manager-address model

Current model:
- Connect request carries kube flags and kubeconfig.
- userd/rootd create k8s cluster objects.
- traffic-manager reached through k8s service resolution and port-forward.

Planned model:
- Connect request carries manager address directly, for example host:port.
- userd/rootd dial traffic-manager directly with standard gRPC transport.
- No k8s client construction in connect path.

### B. Make namespace selection explicit and static per connection

Current model:
- mapped namespaces can be inferred/expanded via k8s namespace watch.

Planned model:
- Namespaces are provided directly via CLI parameter and treated as fixed set.
- No namespace watcher startup.

### C. Feature degradation policy for removed k8s-dependent UX

For requested features, return deterministic user-facing errors:
- gather logs: not implemented without kubernetes access
- helm commands: not implemented without kubernetes access
- intercept completion: disabled (no dynamic completion)
- symbolic service/port resolution (also-proxy related service resolution path): not implemented
- `--proxy-via`: not implemented in direct mode
- `WaitForAgentIP`/agent direct pod access flows: not implemented in direct mode
- kube-dependent CLI commands (`list-contexts`, `list-namespaces`, `genyaml`, kube-dependent config paths): not implemented
- Docker daemon mode and kubeauth bootstrap: unsupported in this architecture

### D. Session identity and compatibility model for direct mode

- Daemon/session identity key: `manager-address + connection-name + namespace + containerized-flag`.
- `CheckStatus`/`UpdateStatus` compatibility compares direct-mode inputs only (no kubecontext/kubeconfig/server checks).
- Restart required when direct-mode identity/routing fields change.

### E. Namespace contract in direct mode

- Namespaces are supplied explicitly through CLI connect parameters.
- If namespace is omitted, use deterministic CLI default (no kubeconfig lookup).
- Namespace set is static per session; access outside managed namespaces returns validation error.

### F. Manager metadata source in direct mode

- `ConnectInfo.ManagerInstallId` is sourced from traffic-manager RPC/session metadata.
- No local Kubernetes namespace lookup is used for manager install ID.

## Behavior matrix (resolved findings)

- Direct manager transport security: rely on user-managed `kubectl port-forward` endpoint for this migration; no new TLS/cert distribution design in scope.
- Agent direct port-forward optimization (`cluster.agentPortForward`): disabled by default; traffic routes via traffic-manager.
- Docker mode: unsupported.
- `--proxy-via`: not implemented.
- Symbolic service/port reroute requiring k8s resolution: not implemented.
- Kube-dependent CLI commands: not implemented.

## Phased implementation plan

## Phase 0: Guardrails and compatibility strategy

Scope:
- Define rollout mode and compatibility window.

Tasks:
- Decide whether this is:
  - hard break (remove k8s flags immediately), or
  - staged deprecation (accept flags but ignore/warn).
- Add explicit release-note entries and docs updates in later implementation PRs.
- Define exact user-visible error strings for each not-implemented path.
- Record explicit assumptions:
  - manager address is typically a user-provided `kubectl port-forward` endpoint
  - Docker mode unsupported
  - `cluster.agentPortForward` disabled by default

Exit criteria:
- Team decision recorded.
- Error message contract agreed.

## Phase 1: API and CLI surface redesign

Scope:
- Introduce manager address as first-class connect input.
- Remove kubeconfig-driven connect requirement.

Primary files:
- [rpc/connector/connector.proto](rpc/connector/connector.proto)
- [rpc/daemon/daemon.proto](rpc/daemon/daemon.proto)
- [pkg/client/cli/daemon/request.go](pkg/client/cli/daemon/request.go)

Tasks:
- Add ConnectRequest field(s) for direct manager endpoint.
- Add daemon NetworkConfig field(s) for direct manager endpoint.
- Add CLI flag(s), for example manager-address, connection-name, namespace(s).
- Remove or deprecate kube flags in connect command parsing.
- Remove kubeconfig stdin parsing flow from connect path.
- Define new daemon identity construction from direct-mode fields.

Exit criteria:
- Connector and daemon request structures can express direct manager connection without kube flags/config.

## Phase 2: Replace manager dial path (remove k8s port-forward)

Scope:
- Stop using [pkg/client/k8s/connect.go](pkg/client/k8s/connect.go) for manager connectivity.
- Disable direct client->agent pod port-forward optimization.

Primary files:
- [pkg/client/userd/trafficmgr/session.go](pkg/client/userd/trafficmgr/session.go)
- [pkg/client/rootd/session.go](pkg/client/rootd/session.go)
- [pkg/client/k8s/connect.go](pkg/client/k8s/connect.go)

Tasks:
- userd connectMgr/reconnectManager:
  - replace Cluster.ConnectToManager with direct gRPC dial from provided manager address.
- rootd createSession:
  - stop creating Kubeconfig/Cluster and dial manager directly.
- remove manager service resolution and k8s port-forward resolver usage from connect flow.
- keep tunnel/routing path via traffic-manager first (no direct agent dial path in direct mode).
- ensure `cluster.agentPortForward` default is false and respected in direct mode.

Exit criteria:
- CLI -> userd -> rootd startup reaches traffic-manager without any k8s API call.
- No required client runtime dependency on direct agent pod connectivity.

## Phase 3: Remove cluster checks and namespace watch

Scope:
- Eliminate client-side k8s cluster probing and dynamic namespace tracking.

Primary files:
- [pkg/client/k8s/cluster.go](pkg/client/k8s/cluster.go)
- [pkg/client/k8s/cani.go](pkg/client/k8s/cani.go)
- [pkg/client/userd/trafficmgr/session.go](pkg/client/userd/trafficmgr/session.go)

Tasks:
- Remove/retire server version check.
- Remove manager namespace discovery via service scans.
- Remove RBAC self-checks and namespace watcher startup.
- Keep mapped namespaces as explicit CLI-provided list only.
- Define validation semantics when requested workload/namespace is outside configured namespace set.

Exit criteria:
- No namespace watches, no discovery checks, no can-i calls in client-side runtime.

## Phase 4: Remove kubeconfig propagation and root auth patching

Scope:
- Stop passing kube flags/kubeconfig from userd to rootd.

Primary files:
- [pkg/client/userd/trafficmgr/session.go](pkg/client/userd/trafficmgr/session.go)
- [pkg/client/k8s/config.go](pkg/client/k8s/config.go)
- [pkg/client/rootd/session.go](pkg/client/rootd/session.go)

Tasks:
- Remove CreateExternalKubeConfig handoff.
- Remove dependence on k8s.NewKubeconfig and k8s.NewCluster in rootd session init.
- Trim daemon NetworkConfig fields that exist only for k8s auth/bootstrap.
- Redesign `CheckStatus`/`UpdateStatus` to compare direct-mode compatibility fields only.
- Source manager install ID from manager RPC/session metadata.
- Introduce temporary adapter layer for session interfaces still exposing kube/client-go types.

Exit criteria:
- Root daemon startup does not require kubeconfig fields.

## Phase 5: Degrade requested features to not-implemented

Scope:
- Implement explicit not-implemented behavior for all requested features.

Primary files:
- [pkg/client/userd/trafficmgr/gather_logs.go](pkg/client/userd/trafficmgr/gather_logs.go)
- [pkg/client/cli/intercept/command.go](pkg/client/cli/intercept/command.go)
- [pkg/client/cli/helm/install.go](pkg/client/cli/helm/install.go)
- [pkg/client/rootd/session.go](pkg/client/rootd/session.go)
- [pkg/client/portforward/resolve.go](pkg/client/portforward/resolve.go)
- [pkg/client/cli/cmd/list_contexts.go](pkg/client/cli/cmd/list_contexts.go)
- [pkg/client/cli/cmd/list_namespaces.go](pkg/client/cli/cmd/list_namespaces.go)
- [pkg/client/cli/cmd/genyaml.go](pkg/client/cli/cmd/genyaml.go)
- [pkg/client/cli/connect/connector.go](pkg/client/cli/connect/connector.go)
- [pkg/client/docker/daemon.go](pkg/client/docker/daemon.go)

Tasks:
- Gather logs:
  - return response/error indicating not implemented without kubernetes access.
- Intercept command completion:
  - remove service-list completion, keep static completion only.
- Helm install/upgrade/uninstall:
  - fail fast with not implemented.
- Symbolic service port resolution used by resolve path:
  - return not implemented when resolution would require Kubernetes API.
- `--proxy-via` and `WaitForAgentIP` dependent workflows:
  - fail fast with not implemented in direct mode.
- kube-dependent CLI commands (`list-contexts`, `list-namespaces`, `genyaml`, kube-dependent config paths):
  - fail fast with not implemented.
- Docker connect mode:
  - fail fast with unsupported/not implemented in this architecture.

Exit criteria:
- Requested feature degradations match exact requirement text.

## Phase 6: Remove dead code and dependencies

Scope:
- Clean up unused k8s-only paths from client-side modules.

Candidate removals/refactors:
- [pkg/client/k8s/config.go](pkg/client/k8s/config.go) structures used only by removed paths.
- [pkg/client/k8s/connect.go](pkg/client/k8s/connect.go) if no longer used.
- [pkg/client/portforward/resolve.go](pkg/client/portforward/resolve.go) k8s-backed resolve helpers if no longer needed.
- [pkg/client/cli/connect/connector.go](pkg/client/cli/connect/connector.go) docker launch k8s helper path.
- [pkg/client/cli/daemon/userd.go](pkg/client/cli/daemon/userd.go) command kubeconfig helpers if no longer used.
- [pkg/client/agentpf/](pkg/client/agentpf/) direct agent pod-access path if fully unused in direct mode.
- kubeauth bootstrap paths under [pkg/client/docker/kubeauth/](pkg/client/docker/kubeauth/).

Exit criteria:
- No runtime client-side imports of k8sapi/kubernetes client-go for connect/intercept workflows.

## Phase 7: Tests and validation updates

Scope:
- Update tests from kubeconfig/port-forward assumptions to direct manager address assumptions.

Primary files to review:
- [integration_test/itest/traffic_manager.go](integration_test/itest/traffic_manager.go)
- Connect and daemon-related integration/unit tests that currently build rest config from kubeconfig.

Tasks:
- Replace traffic-manager test dial helper to direct endpoint approach.
- Remove tests asserting namespace watch, cluster check, kube flag propagation.
- Add tests for:
  - missing manager-address validation
  - successful direct manager connection
  - not-implemented feature responses
- Add tests for:
  - identity key construction from manager-address/connection-name/namespace/containerized
  - direct-mode status compatibility and restart-required conditions
  - unsupported Docker mode behavior

Exit criteria:
- Test suite reflects the no-kubernetes-client architecture.

## Risk assessment

- Authentication and transport to traffic-manager:
  - This plan intentionally relies on user-operated `kubectl port-forward`; broader direct TLS/auth design is deferred.
- Backward compatibility:
  - Existing users/scripts relying on kube flags and helm commands will break without migration messaging.
- Docker daemon path:
  - Docker mode is intentionally unsupported in this architecture.
- Product scope shift:
  - Removing cluster API dependence and disabling `agentPortForward` changes performance/behavior and may impact docs/support.

## Suggested rollout strategy

1. Land API surface changes and direct manager dialing behind a feature gate.
2. Add not-implemented responses for removed features.
3. Remove k8s code paths after direct mode is stable.
4. Remove deprecated CLI flags and proto fields in a follow-up release.

## Deliverables for implementation phase

- Updated protobuf contracts and generated code.
- Updated CLI help and command behavior.
- Removed/disabled k8s-dependent runtime paths.
- Updated tests and docs.
- Migration notes for users.
