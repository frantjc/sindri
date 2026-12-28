//go:build dagger

package sindri_test

import (
	"context"
	"testing"

	"dagger.io/dagger/core"
	"github.com/frantjc/sindri/internal/testutil"
	"github.com/stretchr/testify/require"
)

// TestImageDocker checks that the image's docker CLI, which the dagger CLI
// starts an engine with, reaches a Docker daemon whose socket is mounted
// into it, as the README's examples mount the host's.
func TestImageDocker(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dag, ctr := testutil.Container(t, "steamapps")
	sock := "/var/run/docker.sock"

	// Given "dockerd", the image's entrypoint adds no --host, so the daemon
	// listens only on its default socket, which is exposed for the image to
	// mount.
	daemon, err := dag.Container().From("docker.io/library/docker:29-dind").
		// The daemon can't mount overlays onto the container's own.
		WithMountedTemp("/var/lib/docker").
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

	// The image runs as sindri, which the README's examples let use the
	// host's socket by adding its group.
	_, err = ctr.
		WithUnixSocket(sock, daemon.EndpointByPath(sock).Socket(), core.ContainerWithUnixSocketOpts{Owner: "sindri"}).
		WithExec([]string{"docker", "version"}).
		Sync(ctx)
	require.NoError(t, err)
}
