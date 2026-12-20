#!/usr/bin/env bash
set -euo pipefail

version=$(go run ./cmd/ghplus schema | jq -er .version)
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
  GOOS=${target%_*} GOARCH=${target#*_} go build -trimpath -ldflags='-s -w' -o "$bin" ./cmd/ghplus
  go version -m "$bin" | grep -F "vcs.revision=$revision"
  cp CHANGELOG.md README.md README.ko.md intend.md LICENSE AGENTS.md CONTRIBUTING.md SECURITY.md "$stage/$name/"
  mkdir -p "$stage/$name"/{docs/{en,ko,assets/{brand,demos}},internal/agent}
  cp internal/agent/SKILL.md "$stage/$name/internal/agent/"
  for lang in en ko; do
    cp "docs/$lang/guide.md" "$stage/$name/docs/$lang/"
  done
  cp docs/assets/brand/{banner.svg,ghplus.svg} "$stage/$name/docs/assets/brand/"
  cp docs/assets/demos/profiles.gif "$stage/$name/docs/assets/demos/"
  tar -czf "$out/$name.tar.gz" -C "$stage" "$name"
done
cd "$out"
shasum -a 256 ghplus_*.tar.gz > SHA256SUMS
shasum -a 256 -c SHA256SUMS
