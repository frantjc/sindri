# Modules

A Sindri module is a [Dagger module](https://docs.dagger.io/reference/sdks) named `sindri` with a function that builds the image that a pull asks for:

```graphql
image(name: String!, reference: String!): Container!
```

`name` and `reference` are those of the pull, `<sindri>/<name>:<reference>`. A pull with no tag asks for `latest`. What they mean is up to the module.

First, choose how to run Sindri from [running](running.md): with `dagger`, `kubectl` or `docker`. The examples below run `sindri` itself; running shows where its flags go for each.

Give Sindri a module with `--module`, a local path or a Git reference. The in-tree modules below are in this repository, so give one as a Git reference pinned to a release, such as `github.com/frantjc/sindri/modules/wolfi@v0.2.1`, or as its path in a clone.

## steamapps

[modules/steamapps](https://github.com/frantjc/sindri/tree/main/modules/steamapps) builds dedicated servers for Steam games. `name` is the game and `reference` is its branch on Steam, with `latest` meaning `public`:

```sh
sindri --module github.com/frantjc/sindri/modules/steamapps@v0.2.1
```

```sh
docker pull localhost:5000/valheim
docker pull localhost:5000/valheim:publictest
```

Supported games: `abioticfactor`, `astroneer`, `corekeeper`, `enshrouded`, `palworld`, `satisfactory` and `valheim`.

## wolfi

[modules/wolfi](https://github.com/frantjc/sindri/tree/main/modules/wolfi) builds [Wolfi](https://wolfi.dev) containers with packages installed. `name` is a `/`-separated list of Wolfi packages and `reference` is ignored:

```sh
sindri --module github.com/frantjc/sindri/modules/wolfi@v0.2.1
```

```sh
docker pull localhost:5000/curl
docker pull localhost:5000/curl/jq/git
```

## git

[modules/git](https://github.com/frantjc/sindri/tree/main/modules/git) builds the Dockerfile in a directory of a Git repository. `name` is `<host>/<owner>/<repo>[/<path>]` and `reference` is a branch, tag or commit, with `latest` meaning the repository's `HEAD`:

```sh
sindri --module github.com/frantjc/sindri/modules/git@v0.2.1
```

```sh
docker pull localhost:5000/github.com/frantjc/sindri/modules/git/testdata/dockerfile
docker pull localhost:5000/github.com/frantjc/sindri/modules/git/testdata/dockerfile:main
```

A `.sindri.json`, `.sindri.yaml` or `.sindri.yml` in the directory may set `dockerfile` to build a file other than `Dockerfile`:

```yaml
dockerfile: Containerfile
```

## Bring your own

Write a module named `sindri` with an `image` function in any [Dagger SDK](https://docs.dagger.io/reference/sdks). The in-tree modules, written in Dang, are examples. Then run Sindri with it, from its directory:

```sh
sindri
```

Or from anywhere, with its path or Git reference:

```sh
sindri --module <path or Git reference>
```

How you give Sindri a module of your own depends on how you run it: see [running](running.md).
