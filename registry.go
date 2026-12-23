package sindri

import (
	"net/http"
	"strings"

	"dagger.io/dagger/core"
	"github.com/frantjc/sindri/backend"
	"github.com/frantjc/sindri/internal/httputil"
	"github.com/frantjc/sindri/internal/logutil"
	"github.com/google/uuid"
	"github.com/opencontainers/go-digest"
)

func dig(reference string) (digest.Digest, bool) {
	d := digest.Digest(reference)
	return d, d.Validate() == nil
}

// Image returns the container that the served Sindri module builds for the
// image name at the reference.
func Image(dag *core.Query, name, reference string) *core.Container {
	return new(core.Container).WithGraphQLQuery(
		dag.QueryBuilder().
			Select("sindri").
			Select("image").
			Arg("name", name).
			Arg("reference", reference),
	)
}

// Handler serves the OCI Distribution API for images that the Sindri module
// served in dag's session builds, stored in b.
func Handler(dag *core.Query, b backend.Backend) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v2", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/v2/", http.StatusMovedPermanently)
	})

	if ab, ok := b.(backend.AuthBackend); ok {
		mux.HandleFunc("GET /v2/{$}", func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := logutil.SloggerFrom(ctx)

			handler, err := ab.Root(ctx)
			if err != nil {
				log.Error(err.Error())
				httputil.Error(w, err, "")
				return
			}

			handler.ServeHTTP(w, r)
		})

		mux.HandleFunc("GET /v2/token", func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := logutil.SloggerFrom(ctx)

			handler, err := ab.Token(ctx)
			if err != nil {
				log.Error(err.Error())
				httputil.Error(w, err, "")
				return
			}

			handler.ServeHTTP(w, r)
		})
	} else {
		mux.HandleFunc("GET /v2/{$}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Docker-Distribution-Api-Version", "registry/2.0")
		})
	}

	mux.HandleFunc("GET /v2/{pathname...}", func(w http.ResponseWriter, r *http.Request) {
		pathname := r.PathValue("pathname")
		parts := strings.Split(pathname, "/")
		lenParts := len(parts)
		if lenParts < 3 {
			http.NotFound(w, r)
			return
		}

		apiIndex := lenParts - 2
		api := parts[apiIndex]
		name := strings.Join(parts[:apiIndex], "/")
		reference := parts[lenParts-1]
		ctx := r.Context()
		log := logutil.SloggerFrom(ctx).With("name", name, "reference", reference)
		ctx = logutil.SloggerInto(ctx, log)

		switch api {
		case "manifests":
			d, ok := dig(reference)
			if !ok {
				var err error
				if d, err = b.Store(
					ctx,
					Image(dag, name, reference),
					dag,
					name,
					reference,
				); err != nil {
					log.Error(err.Error())
					httputil.Error(w, err, httputil.CodeManifestUnknown)
					return
				}
			}

			handler, err := b.Manifest(
				ctx,
				name, d,
			)
			if err != nil {
				log.Error(err.Error())
				httputil.Error(w, err, httputil.CodeManifestUnknown)
				return
			}

			handler.ServeHTTP(w, r)
		case "blobs":
			d, ok := dig(reference)
			if !ok {
				httputil.WriteError(w, http.StatusBadRequest, httputil.CodeDigestInvalid, "invalid digest "+reference)
				return
			}

			handler, err := b.Blob(
				ctx,
				name, d,
			)
			if err != nil {
				log.Error(err.Error())
				httputil.Error(w, err, httputil.CodeBlobUnknown)
				return
			}

			handler.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		log := logutil.SloggerFrom(ctx).With("request", uuid.NewString())
		log.Info(r.Method + " " + r.URL.Path)
		mux.ServeHTTP(w, r.WithContext(logutil.SloggerInto(ctx, log)))
	})
}
