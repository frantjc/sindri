//go:build dagger

package wolfi_test

import (
	"testing"

	"github.com/frantjc/sindri/internal/testutil"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/validate"
	"github.com/stretchr/testify/require"
)

func TestModuleWolfiPull(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		path     string
		insecure bool
	}{
		{"one package", "curl", false},
		{"multiple packages", "curl/wget", false},
		// The registry's host isn't one that go-containerregistry uses plain
		// HTTP for unasked, so without name.Insecure, this would try HTTPS and
		// fail.
		{"insecure", "curl", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			i := testutil.Start(t, "wolfi", &testutil.StartOpts{Insecure: tc.insecure})
			nameOpts := []name.Option{}
			if tc.insecure {
				nameOpts = append(nameOpts, name.Insecure)
			}
			ref, err := name.ParseReference(i.Registry()+"/"+tc.path, nameOpts...)
			require.NoError(t, err)
			if tc.insecure {
				require.Equal(t, "http", ref.Context().Scheme())
			}
			img, err := remote.Image(ref, remote.WithContext(ctx), i.Option(), testutil.WithProgress(t))
			require.NoError(t, err)
			// Every blob is downloaded and checked against its digest.
			require.NoError(t, validate.Image(img))
		})
	}
}
