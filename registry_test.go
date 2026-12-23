package sindri_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frantjc/sindri"
	"github.com/frantjc/sindri/backend"
	_ "github.com/frantjc/sindri/backend/bucket"
	specs "github.com/opencontainers/distribution-spec/specs-go/v1"
	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/require"
)

func TestHandlerErrors(t *testing.T) {
	b, err := backend.OpenBackend(t.Context(), "mem://")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, b.Close())
	})

	// Only requests by digest, which never reach the Sindri module, so it
	// needs no Dagger session.
	srv := httptest.NewServer(sindri.Handler(nil, b))
	t.Cleanup(srv.Close)

	missing := digest.FromString("missing").String()

	for _, tc := range []struct {
		name       string
		path       string
		statusCode int
		code       string
	}{
		{"manifest unknown", "/v2/foo/manifests/" + missing, http.StatusNotFound, "MANIFEST_UNKNOWN"},
		{"blob unknown", "/v2/foo/blobs/" + missing, http.StatusNotFound, "BLOB_UNKNOWN"},
		{"digest invalid", "/v2/foo/blobs/latest", http.StatusBadRequest, "DIGEST_INVALID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := http.Get(srv.URL + tc.path)
			require.NoError(t, err)
			defer res.Body.Close()

			require.Equal(t, tc.statusCode, res.StatusCode)
			require.Equal(t, "application/json", res.Header.Get("Content-Type"))

			errRes := specs.ErrorResponse{}
			require.NoError(t, json.NewDecoder(res.Body).Decode(&errRes))
			require.Len(t, errRes.Errors, 1)
			require.Equal(t, tc.code, errRes.Errors[0].Code)
			require.NotEmpty(t, errRes.Errors[0].Message)
		})
	}
}
