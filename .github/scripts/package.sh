#!/usr/bin/env bash
set -euo pipefail

version=$(go run . schema | jq -er .version)
if [[ ! $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ || ${1:-v$version} != "v$version" ]]; then
  echo "Expected a stable tag matching schema version $version" >&2
  exit 1
fi

out=${2:?Provide an unused output directory}
mkdir "$out"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
export CGO_ENABLED=0 COPYFILE_DISABLE=1
revision=$(git rev-parse HEAD)
for target in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  name=ghplus_${version}_$target
  mkdir "$stage/$name"
  bin=$stage/$name/ghplus
  GOOS=${target%_*} GOARCH=${target#*_} go build -trimpath -ldflags='-s -w' -o "$bin" .
  go version -m "$bin" | grep -F "vcs.revision=$revision"
  cp README.md README.ko.md LICENSE AGENTS.md CONTRIBUTING.md SECURITY.md "$stage/$name/"
  mkdir -p "$stage/$name/docs/assets" "$stage/$name/internal/agent"
  cp internal/agent/SKILL.md "$stage/$name/internal/agent/"
  cp docs/guide.md docs/guide.ko.md "$stage/$name/docs/"
  cp docs/assets/{banner.svg,ghplus.svg,profiles.gif} "$stage/$name/docs/assets/"
  tar -czf "$out/$name.tar.gz" -C "$stage" "$name"
done
cd "$out"
shasum -a 256 ghplus_*.tar.gz > SHA256SUMS
shasum -a 256 -c SHA256SUMS
