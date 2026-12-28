# Backends

Sindri stores the images that it builds in a backend, and serves their manifests and blobs from it. Give it one as a URL with `--backend`.

First, choose how to run Sindri from [running](running.md): with `dagger`, `kubectl` or `docker`. The examples below run `sindri` itself; running shows where its flags go, and how to give it credentials, for each.

| Scheme | Backend |
| --- | --- |
| [`file`](#buckets) | A local directory. The default, in `$XDG_CACHE_HOME/sindri`. |
| [`s3`](#buckets) | An S3-compatible bucket. |
| [`gs`](#buckets) | A Google Cloud Storage bucket. |
| [`azblob`](#buckets) | An Azure Blob Storage container. |
| [`mem`](#buckets) | Memory, lost when Sindri stops. |
| [`registry`](#registries) | An OCI registry. |

## Buckets

The `file`, `s3`, `gs`, `azblob` and `mem` schemes open a [gocloud.dev bucket](https://gocloud.dev/howto/blob/). Their URLs and credentials are those of [gocloud.dev](https://gocloud.dev/concepts/urls/).

Sindri also takes `use_signed_urls=true`, for buckets that can sign URLs. Sindri then redirects pulls of blobs to the bucket instead of serving them itself, which is cheaper and likely faster.

In an S3 bucket, with AWS's default credentials, such as from `~/.aws`:

```sh
sindri --backend 's3://<bucket>?use_signed_urls=true'
```

In a local directory:

```sh
sindri --backend 'file:///tmp/sindri?no_tmp_dir=1'
```

`no_tmp_dir=1` writes files next to where they go rather than in a temporary directory, from which they can't be moved onto a mounted volume.

## Registries

`registry://<host>/<repository>` stores images in `<host>/<repository>/<name>` and serves pulls from it, so pulls through Sindri are pulls from the registry.

| Parameter | Description |
| --- | --- |
| `tls_verify=false` | Talk plain HTTP to the registry, such as one on `localhost`. |
| `token_path` | The registry's token endpoint, if not `/token` (`/v2/token` for `gcr.io`). |

Sindri logs in to the registry as the URL's user, `registry://<user>:<password>@<host>/<repository>`, if given one. Otherwise:

- For `ghcr.io`, with a GitHub token, such as from `GITHUB_TOKEN` or `GH_TOKEN`.
- For Azure Container Registry, as Azure's default credentials do.
- For Amazon ECR, as AWS's default credentials do.

In ghcr.io, with a GitHub token:

```sh
GITHUB_TOKEN=ghp_xxx sindri --backend registry://ghcr.io/<owner>/<repository>
```

> ghcr.io makes new packages private, and they must be made public by hand. Until then, the first pull of each `<name>` from Sindri fails.

> This is how I run Sindri myself, with the steamapps module. See the [images that it stores](https://github.com/frantjc?ecosystem=container&tab=packages&repo_name=sindri).
