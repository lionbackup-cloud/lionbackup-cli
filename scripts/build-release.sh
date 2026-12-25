#!/bin/sh
# Reproducible release build: the same commit in the same toolchain image
# (docker/toolchain.Dockerfile) gives the same bytes.
#
#   git clone --branch vX.Y.Z https://git.lionbackup.cloud/lionbackup/lionbackup-cli
#   cd lionbackup-cli && mkdir dist
#   docker run --rm -v "$PWD:/build/src:ro" -v "$PWD/dist:/build/out" \
#     <toolchain image> sh /build/src/scripts/build-release.sh
#
# The tree must be a git checkout of the tagged commit: the build date comes
# from the commit (SOURCE_DATE_EPOCH), never from the clock. Out: the five
# binaries with a .sha256 each and SHA256SUMS, the four Linux packages with
# SHA256SUMS-packages, THIRD-PARTY-LICENSES.txt and VERSION.
set -eu

SRC=/build/src
OUT=/build/out

[ -f "${SRC}/go.mod" ] || { echo "FATAL: no go.mod in ${SRC}" >&2; exit 1; }
[ -d "${OUT}" ] || { echo "FATAL: ${OUT} missing (mount the output dir there)" >&2; exit 1; }
cd "${SRC}"

VERSION="$(cat VERSION)"
echo "${VERSION}" | grep -Eqx '[0-9]+\.[0-9]+\.[0-9]+' \
    || { echo "FATAL: VERSION is not X.Y.Z" >&2; exit 1; }

# As in the image, in case another one runs this: no cgo, no compiler download.
export CGO_ENABLED=0 GOTOOLCHAIN=local
# git refuses a tree owned by another uid ("dubious ownership").
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0='*'
SOURCE_DATE_EPOCH="$(git log -1 --format=%ct)"
export SOURCE_DATE_EPOCH
# RFC 3339, which `lionbackup-cli --version` parses.
DATE="$(date -u -d "@${SOURCE_DATE_EPOCH}" +%Y-%m-%dT%H:%M:%SZ)"
LDFLAGS="-s -w -X main.version=${VERSION} -X main.date=${DATE}"

# -buildvcs=false: the date above is the only trace of the commit, so a source
# archive of the tag builds the same bytes as a clone.
build() { # <goos> <goarch> <file>
    GOOS="$1" GOARCH="$2" go build -trimpath -buildvcs=false -mod=readonly \
        -ldflags "${LDFLAGS}" -o "${OUT}/$3" .
}
build linux amd64 lionbackup-cli-linux-amd64
build linux arm64 lionbackup-cli-linux-arm64
build windows amd64 lionbackup-cli-windows-amd64.exe
build darwin arm64 lionbackup-cli-darwin-arm64
build darwin amd64 lionbackup-cli-darwin-amd64

sh "${SRC}/scripts/third-party-licenses.sh" "${OUT}/THIRD-PARTY-LICENSES.txt"

# The Linux packages of the linux/amd64 binary (packaging/nfpm.yaml). nfpm
# takes no variables in `src`, hence the fixed staging path; every file and the
# package headers carry the commit time (SOURCE_DATE_EPOCH), never the clock.
command -v nfpm >/dev/null || { echo "FATAL: nfpm missing (docker/toolchain.Dockerfile)" >&2; exit 1; }
PKGROOT=/tmp/lionbackup-cli-pkgroot
rm -rf "${PKGROOT}"
mkdir -p "${PKGROOT}/completions" "${PKGROOT}/home"
cp "${OUT}/lionbackup-cli-linux-amd64" "${PKGROOT}/lionbackup-cli"
cp LICENSE.md NOTICE.txt "${OUT}/THIRD-PARTY-LICENSES.txt" "${PKGROOT}/"
# The completions come from the binary itself; the one for this machine runs,
# with an empty home of its own, since it sets up its config folder on start.
host="$(go env GOHOSTOS)-$(go env GOHOSTARCH)"
[ -x "${OUT}/lionbackup-cli-${host}" ] \
    || { echo "FATAL: no lionbackup-cli-${host} built to generate the completions" >&2; exit 1; }
for shell in bash zsh fish; do
    case "${shell}" in
        zsh) file=_lionbackup-cli ;;
        *) file="lionbackup-cli.${shell}" ;;
    esac
    HOME="${PKGROOT}/home" XDG_CONFIG_HOME="${PKGROOT}/home/.config" \
        "${OUT}/lionbackup-cli-${host}" completion "${shell}" > "${PKGROOT}/completions/${file}"
    [ -s "${PKGROOT}/completions/${file}" ] || { echo "FATAL: empty ${shell} completion" >&2; exit 1; }
done
rm -rf "${PKGROOT}/home"
chmod 0755 "${PKGROOT}/lionbackup-cli"
chmod 0644 "${PKGROOT}/LICENSE.md" "${PKGROOT}/NOTICE.txt" "${PKGROOT}/THIRD-PARTY-LICENSES.txt" \
    "${PKGROOT}"/completions/*
touch -d "@${SOURCE_DATE_EPOCH}" "${PKGROOT}"/* "${PKGROOT}"/completions/*
# The names scripts/publish-release.py and scripts/publish-packages.py expect.
DEB="lionbackup-cli_${VERSION}-1_amd64.deb"
RPM="lionbackup-cli-${VERSION}-1.x86_64.rpm"
APK="lionbackup-cli-${VERSION}-r1.x86_64.apk"
ARCH="lionbackup-cli-${VERSION}-1-x86_64.pkg.tar.zst"
package() { # <packager> <file>
    VERSION="${VERSION}" nfpm package --config "${SRC}/packaging/nfpm.yaml" --packager "$1" --target "${OUT}/$2"
}
package deb "${DEB}"
package rpm "${RPM}"
package apk "${APK}"
package archlinux "${ARCH}"
rm -rf "${PKGROOT}"

cd "${OUT}"
BINARIES="lionbackup-cli-linux-amd64 lionbackup-cli-linux-arm64 lionbackup-cli-windows-amd64.exe lionbackup-cli-darwin-arm64 lionbackup-cli-darwin-amd64"
# shellcheck disable=SC2086 # the list splits on purpose
sha256sum ${BINARIES} > SHA256SUMS
for f in ${BINARIES}; do
    sha256sum "${f}" > "${f}.sha256"
done
# A list of its own, as in lionbackup-client. THIRD-PARTY-LICENSES.txt is in
# every package, so the comparison of two builds covers it through this list.
sha256sum "${DEB}" "${RPM}" "${APK}" "${ARCH}" > SHA256SUMS-packages
echo "${VERSION}" > VERSION
