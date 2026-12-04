#!/bin/sh
# curl -fsSL https://raw.githubusercontent.com/walkeravery/howlongyoumfbitch/main/install.sh | sh
set -e

REPO="walkeravery/howlongyoumfbitch"
NAME="howlongyoumfbitch"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "unsupported arch: $arch" >&2; exit 1 ;;
esac
case "$os" in
  darwin|linux) ;;
  *) echo "unsupported os: $os" >&2; exit 1 ;;
esac

url="https://github.com/$REPO/releases/latest/download/${NAME}_${os}_${arch}"

dir="/usr/local/bin"
if [ ! -w "$dir" ]; then
  dir="$HOME/.local/bin"
  mkdir -p "$dir"
fi

echo "downloading $NAME ($os/$arch)..."
curl -fsSL "$url" -o "$dir/$NAME"
chmod +x "$dir/$NAME"

echo "installed to $dir/$NAME"
case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "add this to your shell profile: export PATH=\"$dir:\$PATH\"" ;;
esac
echo
"$dir/$NAME"
