# sindri [![CI](https://github.com/frantjc/sindri/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/frantjc/sindri/actions) [![godoc](https://pkg.go.dev/badge/github.com/frantjc/sindri.svg)](https://pkg.go.dev/github.com/frantjc/sindri)

Sindri is read-only container registry that builds images on-demand, as they are pulled.

## use cases

- You're on a platform team providing base images for application teams, but the tool versions, package registry configurations, and internal certificates that they need are moving targets.
- You want to make edge builds available to users of your project, but they would mostly go unused (e.g. nightly builds).

Generally, any time you want a container image to be available to container runtimes that cannot build images themselves (e.g. Kubernetes), but you don't want to spare the compute and storage to build and store it in case it isn't needed, Sindri can help. Read on for the specific applications that inspired me to build Sindri.

## how it works

Sindri uses [Dagger](https://dagger.io/) to build images on-demand. It can store the built images in various backends, such as in OCI registries, on disk, and in s3-compatible buckets.

### dagger

Any Dagger module "sindri" that exposes a function "image" which takes two strings as arguments ["name" for the `<name>` and "reference" for the `<reference>`](https://github.com/opencontainers/distribution-spec/blob/main/spec.md#pulling-manifests) and returns a Dagger container is supported--just run `sindri` from the module's directory, or point `--module` at it, which takes a local path or a Git reference. See the [modules](modules/) for some cool use-cases. Following is a list of example uses of Sindri's in-tree modules, plus instructions on how to use your own.

#### engine

Sindri needs a Dagger engine. Its image includes the `docker` CLI, so given the host's Docker socket, Dagger starts an engine as a sibling container, `dagger-engine-v<version>`, the same way that the `dagger` CLI does on the host. That's why each example below mounts `/var/run/docker.sock` and adds its group, as the image runs as a non-root user.

- `stat -c` is GNU `stat`'s syntax. On Docker Desktop, the socket is owned by root, so use `--group-add 0` instead.
- The engine keeps running after Sindri stops, which keeps its cache for the next run. Remove it with `docker rm -f dagger-engine-v<version>`.
- Access to the Docker socket is root access to the host. To use an engine that you run yourself instead, leave out the socket and set `DAGGER_ENGINE` on the container to any value that `dagger help engine` lists, e.g. `--env DAGGER_ENGINE=tcp://<host>:<port>`, or `kube-pod://<pod>` for an engine in Kubernetes.

#### steamapps

Run Sindri with the [steamapps](modules/steamapps) module for building containers for Steamapp dedicated servers:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri --debug
```

Then start pulling container images from Sindri:

```sh
docker pull localhost:5000/corekeeper
```

#### wolfi

Run Sindri with the [wolfi](modules/wolfi) module for building Wolfi containers with pre-installed packages:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:wolfi --debug
```

Then start pulling container images from Sindri:

```sh
docker pull localhost:5000/go-1.25
```

#### git

Run Sindri with the [git](modules/git) module for building containers from Git repositories' Dockerfiles:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:git --debug
```

Then start pulling container images from Sindri:

```sh
docker pull localhost:5000/github.com/frantjc/sindri/testdata
```

#### bring your own

Run Sindri from the directory of your module, a Dagger module named "sindri" with a function `image(name: String!, reference: String!): Container!`:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --volume `pwd`:/home/sindri/.local/share/sindri/module --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri --debug
```

Each image includes its module at `/home/sindri/.local/share/sindri/module`, which `SINDRI_MODULE` points `--module` at, so mounting yours there replaces it. To use a module elsewhere, such as a Git reference, pass `--module` or set `SINDRI_MODULE`.

Then start pulling container images built by your module from Sindri:

```sh
docker pull localhost:5000/<name>:<reference>
```

### storage

Sindri supports multiple storage backends for cacheing and serving container image manifests and blobs after they are exported from Dagger. All backends can be used via a [gocloud.dev URL](https://gocloud.dev/concepts/urls/).

#### [gocloud.dev/blob.Bucket](https://gocloud.dev/howto/blob/)

> An additional query parameter is supported by Sindri for opening buckets: `use_signed_urls=true`. Use this to avoid proxying container image content through Sindri for buckets that support it. This feature should reduce cost and improve performance.

Run Sindri using an s3 bucket as its storage backend:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --volume ~/.aws:/home/sindri/.aws --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri --debug --backend s3://<bucket>?use_signed_urls=true
```

Run Sindri using a local directory as its storage backend:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --volume /tmp:/tmp --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri --debug --backend file:///tmp
```

The same pattern follows for any other `gocloud.dev/blob` drivers.

#### OCI registry

Run Sindri using [ghcr.io](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry) as its storage backend:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --env GITHUB_TOKEN=ghp_xxx --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri --debug --backend registry://ghcr.io/<org>/<repo>
```

> ghcr.io creates new container packages as private which must be manually changed to public as of writing. This will cause the first pull of any `<name>` from Sindri using ghcr.io as its storage backend to fail.

> This is actually how I use Sindri personally with the steamapps module--you can see the [stored images on my GitHub page](https://github.com/frantjc?ecosystem=container&tab=packages&repo_name=sindri).

## thx

- [Nixery](https://nixery.dev/) for the idea.
- [Chainguard's registry-redirect](https://github.com/chainguard-dev/registry-redirect) for providing a very useful reference for implementing the [registry backend](backend/registry/).
- [Dagger](https://github.com/dagger/dagger) for being awesome.
