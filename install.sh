#!/bin/sh
# curl -fsSL https://raw.githubusercontent.com/walkeravery/howlongyoudick/main/install.sh | sh
set -e

REPO="walkeravery/howlongyoudick"
NAME="howlongyoudick"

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

dir="${HOWLONG_DIR:-/usr/local/bin}"
if [ ! -w "$dir" ]; then
  dir="$HOME/.local/bin"
  mkdir -p "$dir"
fi

echo "downloading $NAME ($os/$arch)..."
curl -fsSL "$url" -o "$dir/$NAME"
chmod +x "$dir/$NAME"

echo "installed to $dir/$NAME"

# make sure the shell can find it
case ":$PATH:" in
  *":$dir:"*)
    echo
    echo "run: $NAME"
    ;;
  *)
    case "$(basename "${SHELL:-sh}")" in
      zsh) rc="$HOME/.zshrc" ;;
      bash) if [ "$os" = darwin ]; then rc="$HOME/.bash_profile"; else rc="$HOME/.bashrc"; fi ;;
      *) rc="$HOME/.profile" ;;
    esac
    line="export PATH=\"$dir:\$PATH\""
    if ! grep -qsF "$line" "$rc"; then
      printf '\n# added by %s installer\n%s\n' "$NAME" "$line" >> "$rc"
      echo "added $dir to your PATH in $rc"
    fi
    echo
    echo "open a new terminal window, then run: $NAME"
    ;;
esac
