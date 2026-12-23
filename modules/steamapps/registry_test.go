//go:build dagger

package steamapps_test

import (
	"testing"

	"github.com/frantjc/sindri/internal/testutil"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/validate"
	"github.com/stretchr/testify/require"
)

func TestModuleSteamappsPull(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// validate downloads every blob and checks it against its digest,
		// which is too much to do for the largest images, of which only the
		// manifest is.
		validate bool
	}{
		{"corekeeper", true},
		{"satisfactory", false},
		{"valheim", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			i := testutil.Start(t, "steamapps")
			ref, err := name.ParseReference(i.Registry() + "/" + tc.name)
			require.NoError(t, err)
			img, err := remote.Image(ref, remote.WithContext(ctx), i.Option(), testutil.WithProgress(t))
			require.NoError(t, err)
			if tc.validate {
				require.NoError(t, validate.Image(img))
			} else {
				_, err = img.Digest()
				require.NoError(t, err)
			}
		})
	}
}
