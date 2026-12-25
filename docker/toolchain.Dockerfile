# Build toolchain of lionbackup-cli: the Go compiler by digest, plus
# govulncheck, nfpm and the signing tools. Releases are built, packaged and
# signed in it (scripts/build-release.sh, scripts/sign-release.sh) and ci.yml
# checks in it; toolchain.yml publishes it as
# git.<env>/lionbackup-packages/lionbackup-cli-toolchain:<tag>
# (scripts/toolchain-tag.sh), and both workflows run in the image their own
# commit describes.
#
#   docker build -f docker/toolchain.Dockerfile --target toolchain -t lionbackup-cli-toolchain docker
#
# The Go version must match the go directive in go.mod. GOTOOLCHAIN=local keeps
# go.mod from fetching another compiler than the one this image names.
ARG DOCKERHUB_REGISTRY=docker.io
FROM ${DOCKERHUB_REGISTRY}/library/golang:1.27.5-trixie@sha256:523e75d7317f946a01ec5c2be132f9b54a7440a23c82cc1c05410652921e8001 AS toolchain
ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0
# git: the build takes its date from the commit; python3: the publish scripts.
# The golang image brings both today; named here so a slimmer base cannot drop
# them.
# Signing the Windows binary (scripts/sign-release.sh): jsign (below) signs
# through Azure Artifact Signing and runs on Java; osslsigncode checks the
# signature and that it moves onto a rebuilt .exe unchanged.
RUN apt-get update && apt-get install -y --no-install-recommends git python3 \
        default-jre-headless osslsigncode \
    && rm -rf /var/lib/apt/lists/*
# renovate: datasource=go depName=golang.org/x/vuln
RUN go install golang.org/x/vuln/cmd/govulncheck@v1.11.0 \
    && go clean -cache -modcache
# nfpm builds the Linux packages (packaging/nfpm.yaml, scripts/build-release.sh).
# renovate: datasource=go depName=github.com/goreleaser/nfpm/v2
RUN go install github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2 \
    && go clean -cache -modcache
# Bumped by hand, version and SHA-256 together, in every toolchain Dockerfile
# with jsign (wizard, client, Fixpoint, CLI): no merge request builds this
# stage, so a version-only bump would first fail in the public repo's
# toolchain.yml.
#   gh api repos/ebourg/jsign/releases/tags/<version> --jq '.assets[] | select(.name | endswith(".jar")) | .digest'
ARG JSIGN_VERSION=7.6
ARG JSIGN_SHA256=6cf58aa080e7ff82656f320cff8d4a3bff30408df8766806dcba3740dd839fa5
ADD --checksum=sha256:${JSIGN_SHA256} https://github.com/ebourg/jsign/releases/download/${JSIGN_VERSION}/jsign-${JSIGN_VERSION}.jar /opt/jsign/jsign.jar
RUN chmod 0644 /opt/jsign/jsign.jar \
    && printf '#!/bin/sh\nexec java -jar /opt/jsign/jsign.jar "$@"\n' > /usr/local/bin/jsign \
    && chmod 0755 /usr/local/bin/jsign
# The newest Debian packages on every build. Last in the stage, so the cached
# layers above survive; PACKAGES_REFRESH (the Forgejo run ID) makes it a cache
# miss, or the old state would come from the cache.
ARG PACKAGES_REFRESH=0
RUN : "${PACKAGES_REFRESH}" \
    && apt-get update \
    && apt-get upgrade -y -o Dpkg::Options::=--force-confold \
    && rm -rf /var/lib/apt/lists/*
