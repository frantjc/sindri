# Running

Sindri needs a Dagger engine to build images with. Each way of running it below brings one; see [how it works](how-it-works.md#dagger). Each one below serves the steamapps module, but for `dagger start`; see [modules](modules.md) for the others, and your own.

Once Sindri is running, pull from it:

```sh
docker pull localhost:5000/corekeeper
```

## `dagger`

Sindri's repository is a Dagger workspace with a `SindriDev.service` service, which runs Sindri inside of Dagger. Sindri connects back to the engine that runs it (Dagger-in-Dagger), so it needs no Docker socket.

From anywhere, serve a module on port 5000:

```sh
dagger api call -W github.com/frantjc/sindri@v0.2.1 service \
  --module github.com/frantjc/sindri/modules/steamapps@v0.2.1 \
  up --ports 5000:5000
```

`--module` is a [module](modules.md)'s Git reference, which the service gives to `sindri` as is. Or serve a module of your own from its directory with `--source .`, which the service copies in, as Sindri can't see your files from inside of Dagger. With neither, it serves the wolfi module. Sindri stores images in a Dagger cache volume, named by `--cache`, which defaults to `sindri`, so they last between runs, or in the [backend](backends.md) given by `--backend`. Given `--tls-crt` and `--tls-key`, it serves HTTPS.

From a clone of the repository, serve the wolfi module on port 5000:

```sh
dagger start SindriDev.service
```

## `kubectl`

[deploy](https://github.com/frantjc/sindri/tree/main/deploy) is a [kustomization](https://kubectl.docs.kubernetes.io/references/kustomize/) that runs Sindri in the `sindri` namespace:

```sh
kubectl apply -k 'https://github.com/frantjc/sindri/deploy?ref=v0.2.1'
```

It serves the steamapps module, as a Git reference pinned to the same release. It sets `DAGGER_ENGINE=image+kubectl://?namespace=<namespace>`, so the image's `kubectl`, as Sindri's ServiceAccount, starts an engine Pod, `dagger-engine-v<version>-<hash>`, in the namespace. It includes:

- The `sindri` Namespace, which allows privileged Pods, as the engine Pod is privileged.
- The `sindri` ServiceAccount, and a Role and RoleBinding that let it manage the engine Pod: Pods, `pods/exec`, ConfigMaps and Secrets in the namespace.
- The `sindri` Deployment and Service, on port 5000.

The engine Pod outlives Sindri, and Sindri reuses it when it restarts. When the Dagger CLI in Sindri's image changes version, it deletes engine Pods of other versions.

Use a kustomization of your own to change it. For example, to serve the wolfi module and keep the engine's cache on a PersistentVolumeClaim:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - https://github.com/frantjc/sindri/deploy?ref=v0.2.1
patches:
  - target:
      kind: Deployment
      name: sindri
    patch: |
      - op: replace
        path: /spec/template/spec/containers/0/args/0
        value: --module=github.com/frantjc/sindri/modules/wolfi@v0.2.1
      - op: replace
        path: /spec/template/spec/containers/0/env/1/value
        value: image+kubectl://?namespace=$(POD_NAMESPACE)&volume=pvc:dagger-engine
```

`image+kubectl://` takes other parameters, such as `requests` and `limits` for the engine Pod. See [Dagger's docs](https://docs.dagger.io/self-hosting).

Sindri stores images in an `emptyDir` unless given another [backend](backends.md), so they're lost when its Pod is. For more than trying it out, use a bucket or a registry: add `--backend` to the Deployment's `args` with a patch, as above, and give it credentials as environment variables, such as `GITHUB_TOKEN` from a Secret, or with the cloud's workload identity, such as an IAM role for its ServiceAccount.

Container runtimes on the cluster's nodes pull from Sindri, so they must reach it, which the Service alone doesn't let them do. Expose it, such as with an Ingress or a Gateway, and serve it over HTTPS, there or with `--tls-crt` and `--tls-key`. Most runtimes pull only from registries that serve HTTPS, other than on `localhost`.

## `docker`

Sindri's image includes the `docker` CLI. Given the host's Docker socket, Dagger starts an engine next to Sindri as the container `dagger-engine-v<version>`, the same way that the `dagger` CLI does on the host:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
  --module github.com/frantjc/sindri/modules/steamapps@v0.2.1 --debug
```

- The image runs as a non-root user, `sindri`, so `--group-add` gives it the group that owns the socket. `stat -c` is GNU `stat`'s syntax. On Docker Desktop, the socket is owned by root, so use `--group-add 0` instead.
- The engine keeps running after Sindri stops, which keeps its cache for the next run. Remove it with `docker rm -f dagger-engine-v<version>`.
- If the socket isn't at `/var/run/docker.sock`, such as for rootless Docker, Colima or Podman, mount it from where the current Docker context says it is. It still goes at `/var/run/docker.sock` in the container, where the image's `docker` CLI looks for it. This doesn't work for Docker Desktop, whose context's socket can't be mounted, but its `/var/run/docker.sock` can:

  ```sh
  sock="$(docker context inspect --format '{{.Endpoints.docker.Host}}')"
  sock="${sock#unix://}"
  docker run \
    --volume "$sock":/var/run/docker.sock \
    --group-add "$(stat -c %g "$sock")" \
    --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
    --module github.com/frantjc/sindri/modules/steamapps@v0.2.1 --debug
  ```

- Access to the Docker socket is root access to the host. To use an engine that you run yourself instead, leave out the socket and set `DAGGER_ENGINE` to any value that `dagger help engine` lists, such as `--env DAGGER_ENGINE=tcp://<host>:<port>`.

Give `--module` another [module](modules.md), such as wolfi:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
  --module github.com/frantjc/sindri/modules/wolfi@v0.2.1 --debug
```

Or mount your own module and give `--module` its path:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --volume "$(pwd)":/home/sindri/module \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
  --module ./module --debug
```

Sindri stores images in `/home/sindri/.cache/sindri` unless given another [backend](backends.md). Mount a volume there to keep them:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --volume sindri:/home/sindri/.cache/sindri \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
  --module github.com/frantjc/sindri/modules/steamapps@v0.2.1 --debug
```

Give Sindri another [backend](backends.md) with `--backend`, and its credentials as environment variables or mounted files. For example, in ghcr.io with a GitHub token, or in an S3 bucket with credentials from `~/.aws`:

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --env GITHUB_TOKEN \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
  --module github.com/frantjc/sindri/modules/steamapps@v0.2.1 --debug \
  --backend registry://ghcr.io/<owner>/<repository>
```

```sh
docker run \
  --volume /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  --volume ~/.aws:/home/sindri/.aws \
  --publish 5000:5000 --detach --rm ghcr.io/frantjc/sindri:0.2.1 \
  --module github.com/frantjc/sindri/modules/steamapps@v0.2.1 --debug \
  --backend 's3://<bucket>?use_signed_urls=true'
```
