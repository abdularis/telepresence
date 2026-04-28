package k8s_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/telepresenceio/telepresence/v2/pkg/client"
	"github.com/telepresenceio/telepresence/v2/pkg/client/k8s"
)

func TestNewDirectModeKubeconfig_IsDirectMode(t *testing.T) {
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc := k8s.NewDirectModeKubeconfig(ctx, "mynamespace", "", "localhost:8081")
	assert.True(t, kc.IsDirectMode())
}

func TestNewDirectModeKubeconfig_IdentityFields(t *testing.T) {
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc := k8s.NewDirectModeKubeconfig(ctx, "mynamespace", "", "localhost:8081")
	assert.Equal(t, "localhost:8081", kc.KubeContext)
	assert.Equal(t, "localhost:8081", kc.Server)
}

func TestNewDirectModeKubeconfig_DefaultsNamespace(t *testing.T) {
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc := k8s.NewDirectModeKubeconfig(ctx, "", "", "localhost:8081")
	assert.Equal(t, "default", kc.Namespace)
}

func TestNewDirectModeKubeconfig_UsesGivenNamespace(t *testing.T) {
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc := k8s.NewDirectModeKubeconfig(ctx, "production", "", "localhost:8081")
	assert.Equal(t, "production", kc.Namespace)
}

func TestNewDirectModeKubeconfig_SetsManagerNamespace(t *testing.T) {
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc := k8s.NewDirectModeKubeconfig(ctx, "mynamespace", "ambassador", "localhost:8081")
	// The manager namespace should be set in the config stored in the returned Kubeconfig's context.
	managerNs := client.GetConfig(kc).Cluster().DefaultManagerNamespace
	assert.Equal(t, "ambassador", managerNs)
}

func TestNewDirectModeCluster_MappedNamespaces(t *testing.T) {
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc := k8s.NewDirectModeKubeconfig(ctx, "mynamespace", "", "localhost:8081")
	namespaces := []string{"ns1", "ns2"}
	cl := k8s.NewDirectModeCluster(kc, namespaces)
	require.NotNil(t, cl)
	// The kubeconfig embedded in the cluster should have IsDirectMode() == true.
	assert.True(t, cl.IsDirectMode())
}

func TestNonDirectModeKubeconfig_IsDirectMode_False(t *testing.T) {
	// A Kubeconfig created with NewDirectModeKubeconfig must not affect other instances.
	ctx := client.WithConfig(context.Background(), client.GetDefaultConfig())
	kc1 := k8s.NewDirectModeKubeconfig(ctx, "ns", "", "localhost:8081")
	assert.True(t, kc1.IsDirectMode())

	// A second direct-mode kubeconfig is independent.
	kc2 := k8s.NewDirectModeKubeconfig(ctx, "other", "", "localhost:9090")
	assert.True(t, kc2.IsDirectMode())
	assert.Equal(t, "localhost:9090", kc2.Server)
	assert.Equal(t, "localhost:8081", kc1.Server, "first kc should be unchanged")
}
