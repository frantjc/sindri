# How it works

Sindri serves the pull side of the [OCI Distribution API](https://github.com/opencontainers/distribution-spec/blob/main/spec.md#pulling-manifests). It has nothing to push to.

When a container runtime pulls `<sindri>/<name>:<reference>`:

1. It asks Sindri for the manifest of `<name>` at `<reference>`.
2. Sindri calls the `image` function of its [module](modules.md) with `name` and `reference`, which returns a Dagger container.
3. Dagger builds the container. Dagger's cache skips any step that it has already done, so an image whose inputs haven't changed builds quickly.
4. Sindri exports the image to its [backend](backends.md) and serves its manifest.
5. The runtime pulls the image's blobs, which Sindri serves from the backend, or redirects to, for [backends that support it](backends.md#buckets).

A pull by digest, `<sindri>/<name>@sha256:...`, skips the build and serves what the backend already has.

## Dagger

Sindri connects to a Dagger engine when it starts and serves its module in that session. The Dagger CLI in Sindri's image finds an engine the same way that it does anywhere else: `DAGGER_ENGINE` if set, else it starts one. See `dagger help engine`. How you [run](running.md) Sindri decides which engine it uses:

| Running with | Engine |
| --- | --- |
| [`dagger`](running.md#dagger) | The engine that runs Sindri, which Sindri connects to from inside it (Dagger-in-Dagger). |
| [`kubectl`](running.md#kubectl) | A Pod that the image's `kubectl` starts in Sindri's Namespace, with `DAGGER_ENGINE=image+kubectl://`. |
| [`docker`](running.md#docker) | A container that the image's `docker` CLI starts next to Sindri, through the host's Docker socket. |

With `kubectl` and `docker`, the engine is the same version as the Dagger CLI in the image. One of that version that's already running is reused, along with its cache, and outlives Sindri.
