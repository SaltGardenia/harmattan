#!/bin/sh
# Builds every file of a release into a new folder: sh deploy/release.sh 1.2.3 dist
# The same code, version and Go make the same programs, so anyone can check a release by building it again.
set -eu

version="${1:?give a version, such as 1.2.3}"
out="${2:?give a new folder, such as dist}"
case "$version" in *[!0-9A-Za-z.-]* | [!0-9]*) echo "Write the version as a number, such as 1.2.3." >&2 && exit 1 ;; esac
[ ! -e "$out" ] || { echo "$out is already there. Choose a new folder." >&2 && exit 1; }
mkdir -p "$out/.work"
out=$(cd "$out" && pwd)
cd "$(dirname "$0")/.."

for on in ${PLATFORMS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64}; do
  os=${on%/*}
  cpu=${on#*/}
  name="harmattan_${version}_${os}_$cpu"
  box="$out/.work/$name"
  mkdir "$box"
  program=harmattan
  [ "$os" != windows ] || program=harmattan.exe
  GOOS=$os GOARCH=$cpu CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$box/$program" ./cmd/harmattan
  cp LICENSE NOTICE THIRD_PARTY_NOTICES.txt "$box/"
  if [ "$os" = windows ]; then
    (cd "$box" && zip -q "$out/$name.zip" ./*)
  else
    COPYFILE_DISABLE=1 tar --no-xattrs -czf "$out/$name.tar.gz" -C "$box" harmattan LICENSE NOTICE THIRD_PARTY_NOTICES.txt
  fi
  echo "Built $name"
done
rm -r "$out/.work"
cp deploy/install.sh deploy/install.ps1 deploy/server.sh deploy/team.yml deploy/kubernetes.yml "$out/"
cd "$out"
if command -v sha256sum >/dev/null; then sha256sum -- *; else shasum -a 256 -- *; fi >.sums
mv .sums SHA256SUMS
