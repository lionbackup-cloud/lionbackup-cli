#!/usr/bin/env bash

# This script is used to ensure for merge requests the docs are up-to-date via the CI pipeline
# Usage: ./scripts/check-docs.sh (from the cli/ directory)
set -eo pipefail

cd "$(dirname "$0")/.."

before_hash=$(find docs -type f -exec sha256sum {} \; | sort | sha256sum | awk '{print $1}')

# re-generate the docs
go run ./scripts/generate.go

after_hash=$(find docs -type f -exec sha256sum {} \; | sort | sha256sum | awk '{print $1}')

if [[ "$before_hash" == "$after_hash" ]]; then
	echo "Docs are up-to-date"
else
	echo "Changes detected. Docs are *not* up-to-date. Run: cd cli && make generate-docs"
	exit 1
fi
