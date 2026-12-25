#!/bin/sh
# The toolchain image's tag for a Dockerfile: <go version>-<hash of the file
# without comments>, so editing a comment keeps the tag. toolchain.yml publishes
# under it; ci.yml and release.yml look it up to run in the image their own
# commit describes.
#
#   sh scripts/toolchain-tag.sh docker/toolchain.Dockerfile
set -eu

dockerfile="${1:?usage: toolchain-tag.sh <toolchain.Dockerfile>}"
stage="$(grep -v '^[[:space:]]*#' "${dockerfile}" || true)"
go="$(printf '%s\n' "${stage}" | sed -n 's|^FROM .*/golang:\([0-9.]*\)-.*|\1|p')"
[ -n "${go}" ] || { echo "FATAL: no golang version in the FROM line of ${dockerfile}" >&2; exit 1; }
printf '%s-%s\n' "${go}" "$(printf '%s\n' "${stage}" | sha256sum | cut -c1-12)"
