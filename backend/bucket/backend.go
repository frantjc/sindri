package bucket

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"

	"dagger.io/dagger/core"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/frantjc/sindri/backend"
	"github.com/frantjc/sindri/internal/httputil"
	"github.com/frantjc/sindri/internal/logutil"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/uuid"
	"github.com/opencontainers/go-digest"
	"gocloud.dev/blob"
	"gocloud.dev/blob/azureblob"
	"gocloud.dev/blob/fileblob"
	"gocloud.dev/blob/gcsblob"
	"gocloud.dev/blob/memblob"
	"gocloud.dev/blob/s3blob"
	"golang.org/x/sync/errgroup"
)

const (
	useSignedURLsParamKey = "use_signed_urls"
)

func init() {
	backend.RegisterBackend(
		backend.BackendOpenerFunc(func(ctx context.Context, u *url.URL) (backend.Backend, error) {
			q := u.Query()

			useSignedURLs := false
			if useSignedURLsParam := q.Get(useSignedURLsParamKey); useSignedURLsParam != "" {
				q.Del(useSignedURLsParamKey)
				var err error
				if useSignedURLs, err = strconv.ParseBool(useSignedURLsParam); err != nil {
					return nil, err
				}
			}

			v, _ := url.Parse(u.String())
			v.RawQuery = q.Encode()
			bucket, err := blob.OpenBucket(ctx, v.String())
			if err != nil {
				return nil, err
			}

			b := &Bucket{
				Bucket:        bucket,
				UseSignedURLs: useSignedURLs,
				WorkDir:       os.TempDir(),
			}

			return b, nil
		}),
		azureblob.Scheme,
		fileblob.Scheme,
		gcsblob.Scheme,
		memblob.Scheme,
		s3blob.Scheme,
	)
}

type Bucket struct {
	Bucket        *blob.Bucket
	UseSignedURLs bool
	WorkDir       string
}

// muahahahaha
func beforeWrite(getContentLength func() (int64, error)) func(func(any) bool) error {
	return func(asFunc func(any) bool) error {
		putObjectInput := &s3.PutObjectInput{}

		if asFunc(&putObjectInput) {
			contentLength, err := getContentLength()
			if err != nil {
				return err
			}

			putObjectInput.ContentLength = &contentLength
		}

		return nil
	}
}

// manifestOpts and layerOpts are the options for both the manifest and its blobs, so that the
// blobs are those that the manifest describes.
var (
	manifestOpts = core.ContainerManifestOpts{
		ForcedCompression: core.ImageLayerCompressionGzip,
		MediaTypes:        core.ImageMediaTypesOci,
	}
	layerOpts = core.ContainerLayerOpts(manifestOpts)
)

// Store implements backend.Backend.
func (b *Bucket) Store(ctx context.Context, container *core.Container, _ *core.Query, name, reference string) (digest.Digest, error) {
	rawManifest, err := container.Manifest(manifestOpts).Contents(ctx)
	if err != nil {
		return "", err
	}

	d := digest.FromString(rawManifest)
	if err = d.Validate(); err != nil {
		return "", err
	}

	manifest := &v1.Manifest{}
	if err = json.Unmarshal([]byte(rawManifest), manifest); err != nil {
		return "", err
	}

	var (
		eg, egctx = errgroup.WithContext(ctx)
		log       = logutil.SloggerFrom(ctx)
	)

	eg.Go(func() error {
		key := path.Join("manifests", d.String())

		if ok, err := b.Bucket.Exists(egctx, key); ok {
			return nil
		} else if err != nil {
			return err
		}

		log.Debug("cacheing manifest in bucket", "key", key)

		return b.Bucket.WriteAll(egctx, key, []byte(rawManifest), &blob.WriterOptions{
			ContentType: string(manifest.MediaType),
			BeforeWrite: beforeWrite(func() (int64, error) {
				return int64(len(rawManifest)), nil
			}),
		})
	})

	for _, descriptor := range append([]v1.Descriptor{manifest.Config}, manifest.Layers...) {
		eg.Go(func() error {
			key := path.Join("blobs", descriptor.Digest.String())

			if ok, err := b.Bucket.Exists(egctx, key); ok {
				return nil
			} else if err != nil {
				return err
			}

			log.Debug("cacheing blob in bucket", "key", key, "mediaType", descriptor.MediaType)

			var (
				layer = container.Layer(descriptor.Digest.String(), layerOpts)
				opts  = &blob.WriterOptions{
					ContentType: string(descriptor.MediaType),
					BeforeWrite: beforeWrite(func() (int64, error) {
						return descriptor.Size, nil
					}),
				}
			)

			// Blobs are exported to disk to be uploaded, even small ones:
			// File.contents is a GraphQL string, which can't carry the bytes
			// of a gzipped blob intact.
			tmp := filepath.Join(b.WorkDir, uuid.NewString())
			if _, err := layer.Export(egctx, tmp); err != nil {
				return err
			}
			defer os.Remove(tmp)

			f, err := os.Open(tmp)
			if err != nil {
				return err
			}
			defer f.Close()

			return b.Bucket.Upload(egctx, key, f, opts)
		})
	}

	if err = eg.Wait(); err != nil {
		return "", err
	}

	return d, nil
}

// Manifest implements backend.Backend.
func (b *Bucket) Manifest(ctx context.Context, name string, reference digest.Digest) (http.Handler, error) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := path.Join("manifests", reference.String())

		attr, err := b.Bucket.Attributes(ctx, key)
		if err != nil {
			httputil.Error(w, err, httputil.CodeManifestUnknown)
			return
		}

		w.Header().Set("Docker-Content-Digest", reference.String())

		if b.UseSignedURLs {
			signedURL, err := b.Bucket.SignedURL(ctx, key, nil)
			if err != nil {
				httputil.Error(w, err, httputil.CodeManifestUnknown)
				return
			}

			http.Redirect(w, r, signedURL, http.StatusTemporaryRedirect)
			return
		}

		w.Header().Set("Content-Type", attr.ContentType)
		w.Header().Set("Content-Length", fmt.Sprint(attr.Size))

		rc, err := b.Bucket.NewReader(ctx, key, nil)
		if err != nil {
			httputil.Error(w, err, httputil.CodeManifestUnknown)
			return
		}
		defer rc.Close()

		_, _ = io.Copy(w, rc)
	}), nil
}

// Blob implements backend.Backend.
func (b *Bucket) Blob(ctx context.Context, name string, reference digest.Digest) (http.Handler, error) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := path.Join("blobs", reference.String())

		attr, err := b.Bucket.Attributes(ctx, key)
		if err != nil {
			httputil.Error(w, err, httputil.CodeBlobUnknown)
			return
		}

		w.Header().Set("Docker-Content-Digest", reference.String())

		if b.UseSignedURLs {
			signedURL, err := b.Bucket.SignedURL(ctx, key, nil)
			if err != nil {
				httputil.Error(w, err, httputil.CodeBlobUnknown)
				return
			}

			http.Redirect(w, r, signedURL, http.StatusTemporaryRedirect)
			return
		}

		w.Header().Set("Content-Type", attr.ContentType)
		w.Header().Set("Content-Length", fmt.Sprint(attr.Size))

		rc, err := b.Bucket.NewReader(ctx, key, nil)
		if err != nil {
			httputil.Error(w, err, httputil.CodeBlobUnknown)
			return
		}
		defer rc.Close()

		_, _ = io.Copy(w, rc)
	}), nil
}

func (b *Bucket) Close() error {
	return b.Bucket.Close()
}
