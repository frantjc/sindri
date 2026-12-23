//go:build dagger

package wolfi_test

import (
	"path"
	"testing"

	"dagger.io/dagger/core"
	"github.com/frantjc/sindri/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestModuleWolfiPodmanPull(t *testing.T) {
	t.Parallel()
	i := testutil.Start(t, "wolfi")

	_, err := i.Bind(i.Dag.Container().From("quay.io/podman/stable:latest")).
		WithNewFile(path.Join("/etc/containers/certs.d", i.Registry(), "ca.crt"), string(i.CACert)).
		// vfs, as overlays can't be mounted onto the container's own.
		WithExec([]string{"podman", "--storage-driver", "vfs", "pull", i.Registry() + "/curl"}, core.ContainerWithExecOpts{
			InsecureRootCapabilities: true,
		}).
		Sync(t.Context())
	require.NoError(t, err)
}
