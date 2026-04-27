# Kubernetes API Usage Inventory (CLI, userd, rootd)

This file lists where Telepresence client-side components currently depend on kubeconfig and/or Kubernetes API access.

## Core connection path (traffic-manager)

- [pkg/client/k8s/connect.go](pkg/client/k8s/connect.go)
  - Resolves traffic-manager Service to Pod and opens gRPC over Kubernetes port-forward.
  - Uses [pkg/client/portforward/resolve.go](pkg/client/portforward/resolve.go), portforward resolver/dialer.

- [pkg/client/portforward/resolve.go](pkg/client/portforward/resolve.go)
  - Reads Services/Pods and watches Pods to resolve a target pod.

## Kubeconfig loading and client creation

- [pkg/client/k8s/config.go](pkg/client/k8s/config.go)
  - Loads kubeconfig from flags/data.
  - Builds rest config and kubernetes clientset.
  - Applies telepresence.io kubeconfig extension.

- [pkg/client/cli/daemon/request.go](pkg/client/cli/daemon/request.go)
  - Defines kubernetes flags for connect flow.
  - Reads kubeconfig from stdin/data.
  - Namespace/cluster autocompletion via live Kubernetes API calls.

- [pkg/client/cli/daemon/userd.go](pkg/client/cli/daemon/userd.go)
  - Builds command kubeconfig from active session or flags.

## Cluster validation and namespace behavior

- [pkg/client/k8s/cluster.go](pkg/client/k8s/cluster.go)
  - Discovery ServerVersion check.
  - traffic-manager Service existence checks.
  - Manager namespace discovery via Service lookups and RBAC checks.
  - Namespace watch to track accessible namespaces.
  - Namespace install ID lookup.

- [pkg/client/k8s/cani.go](pkg/client/k8s/cani.go)
  - RBAC checks (SelfSubjectAccessReview style) for port-forward capability.

## user daemon session setup and reconnect

- [pkg/client/userd/trafficmgr/session.go](pkg/client/userd/trafficmgr/session.go)
  - Creates cluster object from kubeconfig.
  - Connects to traffic-manager via k8s connect path.
  - Generates external kubeconfig for root daemon auth handoff.
  - Reconnect path reuses cluster-based manager connection.
  - Namespace event handler updates DNS domains in root daemon.

## root daemon dependencies

- [pkg/client/rootd/session.go](pkg/client/rootd/session.go)
  - Creates kubeconfig/cluster in createSession.
  - Connects to traffic-manager via cluster connect path.
  - Resolves symbolic service ports through Kubernetes API (ResolveServiceAndPort).

- [pkg/client/rootd/in_process.go](pkg/client/rootd/in_process.go)
  - In-process root session expects a k8s cluster object.

## Additional feature paths requested for removal/degradation

- Gather logs from cluster
  - [pkg/client/userd/trafficmgr/gather_logs.go](pkg/client/userd/trafficmgr/gather_logs.go)
  - Lists pods and streams logs for manager/agents.

- Intercept command completion via cluster service listing
  - [pkg/client/cli/intercept/command.go](pkg/client/cli/intercept/command.go)

- Helm install/upgrade/uninstall (cluster-managed feature)
  - [pkg/client/cli/helm/install.go](pkg/client/cli/helm/install.go)

- Docker daemon launch helper currently requiring k8s clientset
  - [pkg/client/cli/connect/connector.go](pkg/client/cli/connect/connector.go)

## Proto fields currently carrying kubeconfig/k8s routing context

- [rpc/connector/connector.proto](rpc/connector/connector.proto)
  - ConnectRequest: kube_flags, manager_namespace, kubeconfig_data.

- [rpc/daemon/daemon.proto](rpc/daemon/daemon.proto)
  - NetworkConfig: manager_namespace, kube_flags, kubeconfig_data.
