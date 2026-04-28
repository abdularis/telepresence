package k8s

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/blang/semver/v4"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	"github.com/telepresenceio/clog"
	"github.com/telepresenceio/telepresence/rpc/v2/manager"
	"github.com/telepresenceio/telepresence/v2/pkg/client"
	grpcClient "github.com/telepresenceio/telepresence/v2/pkg/grpc/client"
)

// NewDirectModeKubeconfig creates a Kubeconfig stub for connections that bypass the Kubernetes API.
// KubeContext and Server are set to managerAddress so they serve as a stable identity key.
func NewDirectModeKubeconfig(ctx context.Context, namespace, managerNamespace, managerAddress string) *Kubeconfig {
	if namespace == "" {
		namespace = "default"
	}
	if managerNamespace != "" {
		// Isolate the config change to this context so we don't affect callers.
		newCtx := client.WithConfig(ctx, client.GetConfig(ctx))
		client.GetConfig(newCtx).Cluster().DefaultManagerNamespace = managerNamespace
		ctx = newCtx
	}
	return &Kubeconfig{
		Context:          ctx,
		Namespace:        namespace,
		KubeContext:      managerAddress,
		Server:           managerAddress,
		OriginalFlagMap:  map[string]string{},
		EffectiveFlagMap: map[string]string{"manager-address": managerAddress},
		directMode:       true,
	}
}

// NewDirectModeCluster creates a Cluster that holds only the identity and namespace fields needed for
// direct-mode connections. No Kubernetes API server version check or namespace watching is performed.
func NewDirectModeCluster(kc *Kubeconfig, namespaces []string) *Cluster {
	c := &Cluster{Kubeconfig: kc}
	// Directly set mapped namespaces without calling SetMappedNamespaces, which would call
	// refreshNamespaces → canAccessNS → k8sapi.CanI and panic with no k8s interface in context.
	c.MappedNamespaces = namespaces
	mapped := make(map[string]bool, len(namespaces))
	for _, ns := range namespaces {
		mapped[ns] = true
	}
	c.currentMappedNamespaces = mapped
	return c
}

// ConnectToManagerDirect dials the traffic-manager at the given host:port without Kubernetes port-forward.
// The caller must close the returned conn on error paths.
func ConnectToManagerDirect(dialCtx context.Context, address string) (conn *grpc.ClientConn, name string, ver semver.Version, err error) {
	fmt.Println("connecting grpc")

	conn, err = grpcClient.DialGRPC(dialCtx, address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{Time: 24 * time.Hour, Timeout: 20 * time.Second}),
		grpc.WithIdleTimeout(0),
	)

	fmt.Println("grpc err: ", err)

	if err != nil {
		return nil, "", ver, fmt.Errorf("dial manager direct: %w", err)
	}
	defer func() {
		if err != nil {
			conn.Close()
		} else {
			clog.Infof(dialCtx, "Connected to Manager %s", ver)
		}
	}()
	vi, err := getVersion(dialCtx, manager.NewManagerClient(conn))
	if err != nil {
		return conn, "", ver, client.CheckTimeout(dialCtx, fmt.Errorf("dial manager direct: %w", err))
	}
	verStr := strings.TrimPrefix(vi.Version, "v")
	ver, err = semver.Parse(verStr)
	if err != nil {
		err = fmt.Errorf("failed to parse manager version %q: %w", verStr, err)
	}
	return conn, vi.Name, ver, err
}
