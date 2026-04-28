package daemon_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/telepresenceio/telepresence/v2/pkg/client/cli/daemon"
	"github.com/telepresenceio/telepresence/v2/pkg/ioutil"
)

func TestDaemonInfoFileName(t *testing.T) {
	tests := []struct {
		name        string
		namespace   string
		result      string
		inContainer bool
	}{
		{name: "the-cure", namespace: "ns1", result: "the-cure-ns1-cn.json", inContainer: true},
		{name: "arn:aws:eks:us-east-2:914373874199:cluster/test-auth", namespace: "ns1", result: "arn_aws_eks_us-east-2_914373874199_cluster_test-auth-ns1-cn.json", inContainer: true},
		{name: "gke_datawireio_us-central1-b_kube-staging-apps-1", namespace: "ns1", result: "gke_datawireio_us-central1-b_kube-staging-apps-1-ns1-cn.json", inContainer: true},
		{name: "the-cure", namespace: "ns1", result: "daemon.json", inContainer: false},
	}
	for _, test := range tests {
		di := daemon.NewIdentifier("", test.name, test.namespace, test.inContainer)
		result := di.InfoFileName()
		if result != test.result {
			t.Fatalf("DaemonInfoFile gave bad output; expected %s got %s", test.result, result)
		}
	}
}

func TestSafeContainerName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			"@",
			"a",
		},
		{
			"@x",
			"ax",
		},
		{
			"x@",
			"x_",
		},
		{
			"x@y",
			"x_y",
		},
		{
			"x™y", // multibyte char
			"x_y",
		},
		{
			"x™", // multibyte char
			"x_",
		},
		{
			"_y",
			"ay",
		},
		{
			"_y_",
			"ay_",
		},
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ioutil.SafeName(tt.name); got != tt.want {
				t.Errorf("SafeName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIdentifierFromFlagsDirectMode_NoK8sAccess(t *testing.T) {
	// IdentifierFromFlags with a manager address should succeed without needing a kubeconfig file.
	ctx := context.Background()
	id, err := daemon.IdentifierFromFlags(ctx, "", map[string]string{"namespace": "myns"}, nil, false, "localhost:8081")
	require.NoError(t, err)
	assert.Equal(t, "localhost:8081", id.KubeContext)
	assert.Equal(t, "myns", id.Namespace)
	assert.False(t, id.Containerized)
}

func TestIdentifierFromFlagsDirectMode_DefaultNamespace(t *testing.T) {
	ctx := context.Background()
	id, err := daemon.IdentifierFromFlags(ctx, "", map[string]string{}, nil, false, "localhost:8081")
	require.NoError(t, err)
	assert.Equal(t, "localhost:8081", id.KubeContext)
	assert.Equal(t, "default", id.Namespace)
}

func TestIdentifierFromFlagsDirectMode_NameIncludesAddress(t *testing.T) {
	ctx := context.Background()
	id, err := daemon.IdentifierFromFlags(ctx, "", map[string]string{"namespace": "staging"}, nil, false, "localhost:8081")
	require.NoError(t, err)
	// The auto-generated name should be derived from the manager address and namespace.
	assert.Contains(t, id.Name, "localhost")
	assert.Contains(t, id.Name, "staging")
}

func TestIdentifierFromFlagsDirectMode_CustomName(t *testing.T) {
	ctx := context.Background()
	id, err := daemon.IdentifierFromFlags(ctx, "my-conn", map[string]string{"namespace": "myns"}, nil, false, "localhost:8081")
	require.NoError(t, err)
	assert.Equal(t, "my-conn", id.Name)
}
