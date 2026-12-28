#!/bin/sh
# Pins the refs to Sindri in the given files to a release: its image to
# VERSION, e.g. 1.2.3, and its Git refs to TAG, e.g. v1.2.3. Running it again
# with the same release changes nothing.
#
# Only refs that are used as such are pinned: images in commands and
# newTag, but not the name of an image that kustomize sets the tag of, nor
# one in prose; and the workspace that `dagger -W` runs and the
# kustomization that `kubectl apply -k` applies; the version that
# `binary --version` builds; and the in-tree modules that `--module` serves,
# but not a path within one, such as the git module's testdata.
set -eu

: "${VERSION:?}" "${TAG:?}"

image="ghcr.io/frantjc/sindri"

for f in "$@"; do
	sed -E -i \
		-e "/name: /!s#([[:space:]])ghcr\.io/frantjc/sindri(:[^[:space:]]+)?([[:space:]]|\$)#\1${image}:${VERSION}\3#g" \
		-e "s#(newTag: )[^[:space:]]+\$#\1${VERSION}#" \
		-e "s#(-W github\.com/frantjc/sindri)(@[A-Za-z0-9._+-]+)?([^A-Za-z0-9._+/@-]|\$)#\1@${TAG}\3#g" \
		-e "s#(github\.com/frantjc/sindri/deploy\?ref=)[A-Za-z0-9._+-]+#\1${TAG}#g" \
		-e "s#(binary --version )v[^[:space:]]+#\1${TAG}#g" \
		-e "s#(github\.com/frantjc/sindri/modules/[a-z]+)(@[A-Za-z0-9._+-]+)?([^A-Za-z0-9._+/@-]|\$)#\1@${TAG}\3#g" \
		"$f"
done
