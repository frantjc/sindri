# sindri docs

Sindri is a read-only container registry that builds images on demand, as they are pulled, with a [Dagger](https://dagger.io/) module, and stores them in a backend so that each is built once.

- [Install](#install): with Dagger, mise, Docker, Go or a release binary.
- [How it works](how-it-works.md): what happens when an image is pulled from Sindri.
- [Running](running.md): with `dagger`, in Kubernetes with `kubectl` or with `docker`.
- [Modules](modules.md): the in-tree modules, and how to bring your own.
- [Backends](backends.md): where Sindri stores the images it builds.

## Install

With [Dagger](https://dagger.io), build it from source:

```sh
dagger api call -W github.com/frantjc/sindri@v0.2.0 binary --version v0.2.0 -o ./sindri
```

With [mise](https://mise.jdx.dev):

```sh
mise tool-alias set sindri github:frantjc/sindri
mise use --global sindri
```

With Docker, pull Sindri's image, which also has the `dagger`, `docker` and `kubectl` CLIs that it uses to reach an engine. It's tagged with each release's version, its major.minor and its major, such as `1.2.3`, `1.2` and `1`, and `latest`:

```sh
docker pull ghcr.io/frantjc/sindri:0.2.0
```

It includes no [module](modules.md): give it one with `--module`. See [running](running.md).

With Go:

```sh
go install github.com/frantjc/sindri/cmd/sindri@latest
```

Or download a binary for Linux or macOS, on amd64 or arm64, from the [latest GitHub release](https://github.com/frantjc/sindri/releases/latest).

Check that it works:

```sh
sindri --version
```

Outside of its image, `sindri` needs the `dagger` CLI on its `PATH` and a way for it to reach an engine, such as Docker. See [how it works](how-it-works.md#dagger) and [running](running.md).

## Flags

These are the flags of `sindri` in its image, and so their defaults are those of the image.

<!-- sindri --help -->

```
Usage:
  sindri [flags]

Flags:
      --addr string      Address to listen on (default ":5000")
      --backend string   Storage backend URL (default "file:///home/sindri/.cache/sindri?no_tmp_dir=1")
  -d, --debug            Print debug logs
  -h, --help             Help for sindri
      --module string    Sindri module to build images with, a local path or Git reference (default ".")
  -q, --quiet            Minimize logs
      --tls-crt string   TLS certificate file
      --tls-key string   TLS private key file
  -v, --verbose count    More verbose logging
      --version          Version for sindri
```

<!-- /sindri --help -->

Sindri writes the Dagger engine's logs to `$XDG_STATE_HOME/sindri/dagger.log`.
