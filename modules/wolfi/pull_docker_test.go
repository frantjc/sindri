//go:build dagger

package wolfi_test

import (
	"context"
	"path"
	"testing"

	"dagger.io/dagger/core"
	"github.com/frantjc/sindri/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestModuleWolfiDockerPull(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	i := testutil.Start(t, "wolfi")
	sock := "/var/run/docker.sock"

	// Given "dockerd", the image's entrypoint adds no --host, so the daemon
	// listens only on its default socket, which is exposed for the CLI to
	// mount. The daemon pulls, so it's what reaches the registry and trusts
	// its certificate.
	daemon, err := i.Bind(i.Dag.Container().From("docker.io/library/docker:29-dind")).
		// The daemon can't mount overlays onto the container's own.
		WithMountedTemp("/var/lib/docker").
		WithNewFile(path.Join("/etc/docker/certs.d", i.Registry(), "ca.crt"), string(i.CACert)).
		WithExposedUnixSocket(sock).
		AsService(core.ContainerAsServiceOpts{
			Args:                     []string{"dockerd"},
			UseEntrypoint:            true,
			InsecureRootCapabilities: true,
		}).
		Start(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := daemon.Stop(context.WithoutCancel(ctx))
		require.NoError(t, err)
	})

	_, err = i.Dag.Container().
		From("docker.io/library/docker:29-cli").
		WithUnixSocket(sock, daemon.EndpointByPath(sock).Socket()).
		WithExec([]string{"docker", "pull", i.Registry() + "/curl"}).
		Sync(ctx)
	require.NoError(t, err)
}
