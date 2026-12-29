# sindri [![CI](https://github.com/frantjc/sindri/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/frantjc/sindri/actions) [![godoc](https://pkg.go.dev/badge/github.com/frantjc/sindri.svg)](https://pkg.go.dev/github.com/frantjc/sindri) [![license](https://img.shields.io/github/license/frantjc/sindri)](LICENSE)

Sindri is a read-only container registry that builds images on demand, as they are pulled, with [Dagger](https://dagger.io/).

**See the [docs](docs/README.md) for how to use `sindri`**: [running it](docs/running.md) with `dagger`, `kubectl`, or `docker`; its [modules](docs/modules.md); its storage [backends](docs/backends.md); and [how it works](docs/how-it-works.md).

## use cases

Any time you want a container image to be available to container runtimes that cannot build images themselves, such as Kubernetes, but you don't want to spare the compute and storage to build and store it in case it isn't needed, Sindri can help.

- You're on a platform team providing base images for application teams, but the tool versions, package registry configurations, and internal certificates that they need are moving targets. For example, see the [wolfi module](docs/modules.md#wolfi).
- You want to make edge builds of your project available to its users, but they would mostly go unused, such as nightly builds. For example, see the [git module](docs/modules.md#git).
- You want to run dedicated servers for Steam games such that the game files are actually in the image layers. See the [steamapps module](docs/modules.md#steamapps). This is the original use case and the default module.
- [You want to build images on demand your own way](docs/modules.md#bring-your-own).

## thx

- [Nixery](https://nixery.dev/) for the idea.
- [Chainguard's registry-redirect](https://github.com/chainguard-dev/registry-redirect) for providing a very useful reference for implementing the [registry backend](backend/registry/).
- [Dagger](https://dagger.io/) for being awesome.
