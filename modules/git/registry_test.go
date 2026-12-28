//go:build dagger

package git_test

import (
	"testing"

	"github.com/frantjc/sindri/internal/testutil"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/validate"
	"github.com/stretchr/testify/require"
)

func TestModuleGitPull(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		path string
	}{
		{"Dockerfile", "github.com/frantjc/sindri/modules/git/testdata/dockerfile"},
		{"Containerfile", "github.com/frantjc/sindri/modules/git/testdata/containerfile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			i := testutil.Start(t, "git")
			ref, err := name.ParseReference(i.Registry() + "/" + tc.path)
			require.NoError(t, err)
			img, err := remote.Image(ref, remote.WithContext(ctx), i.Option(), testutil.WithProgress(t))
			require.NoError(t, err)
			// Every blob is downloaded and checked against its digest.
			require.NoError(t, validate.Image(img))
		})
	}
}
