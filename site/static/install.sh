#!/bin/sh
# Installs smobotctl: downloads the latest release for this machine from
# GitHub, checks it against the release's checksums, and puts the binary in
# ~/.local/bin (or $SMOBOTCTL_INSTALL_DIR). Nothing is run as root and
# nothing else is changed.
#
#   curl -fsSL https://smobotctl.bmorton.dev/install.sh | sh
#
#   SMOBOTCTL_VERSION=v0.3.0   install this release, not the latest
#   SMOBOTCTL_INSTALL_DIR=DIR  put the binary in DIR
#
# Linux and macOS. On Windows, download the zip from
# https://github.com/bmorton/smobotctl/releases/latest
set -eu

repo="bmorton/smobotctl"
dir="${SMOBOTCTL_INSTALL_DIR:-$HOME/.local/bin}"

fail() {
  echo "install.sh: $*" >&2
  exit 1
}

need() {
  command -v "$1" >/dev/null 2>&1 || fail "needs $1, which is not installed"
}

need curl
need tar
need uname

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) fail "no release for $(uname -s); see https://github.com/$repo/releases/latest" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) fail "no release for $(uname -m); see https://github.com/$repo/releases/latest" ;;
esac

tag="${SMOBOTCTL_VERSION:-}"
if [ -z "$tag" ]; then
  # The "latest" page redirects to the newest release's tag.
  url="$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest")" ||
    fail "could not reach GitHub"
  tag="${url##*/}"
fi
case "$tag" in
  v[0-9]*) ;;
  *) fail "could not work out the latest release (got \"$tag\")" ;;
esac

archive="smobotctl_${tag#v}_${os}_${arch}.tar.gz"
base="https://github.com/$repo/releases/download/$tag"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Downloading smobotctl $tag for $os/$arch"
curl -fsSL -o "$tmp/$archive" "$base/$archive" || fail "could not download $base/$archive"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || fail "could not download the checksums"

want="$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")"
[ -n "$want" ] || fail "$archive is not in the release's checksums"
if command -v sha256sum >/dev/null 2>&1; then
  got="$(sha256sum "$tmp/$archive" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  got="$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')"
else
  fail "needs sha256sum or shasum to check the download"
fi
[ "$got" = "$want" ] || fail "checksum mismatch for $archive: got $got, want $want"

tar -xzf "$tmp/$archive" -C "$tmp" smobotctl || fail "could not unpack $archive"
mkdir -p "$dir"
# Move into place in one step, so a running smobotctl is never half-written.
cp "$tmp/smobotctl" "$dir/.smobotctl.tmp"
chmod 755 "$dir/.smobotctl.tmp"
mv -f "$dir/.smobotctl.tmp" "$dir/smobotctl"

echo "Installed $("$dir/smobotctl" version 2>/dev/null | head -n 1) to $dir/smobotctl"
case ":$PATH:" in
  *":$dir:"*) ;;
  *)
    echo
    echo "$dir is not on your PATH. Add it, for example:"
    echo "  echo 'export PATH=\"$dir:\$PATH\"' >> ~/.profile"
    ;;
esac
