#!/bin/bash
set -euo pipefail

BINARY_NAME="jenkins233"
REPO="neko233-com/jenkins233-cli"

detect_os() {
  local os
  os="$(uname -s)"
  case "$os" in
    Linux*)  echo "linux" ;;
    Darwin*) echo "darwin" ;;
    *)       echo "unsupported" ;;
  esac
}

detect_arch() {
  local arch
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64)   echo "amd64" ;;
    aarch64|arm64)  echo "arm64" ;;
    *)              echo "unsupported" ;;
  esac
}

main() {
  local os arch url

  os="$(detect_os)"
  arch="$(detect_arch)"

  if [ "$os" = "unsupported" ]; then
    echo "Error: unsupported OS: $(uname -s)" >&2
    exit 1
  fi

  if [ "$arch" = "unsupported" ]; then
    echo "Error: unsupported architecture: $(uname -m)" >&2
    exit 1
  fi

  url="https://github.com/${REPO}/releases/latest/download/${BINARY_NAME}_${os}_${arch}"

  echo "Installing ${BINARY_NAME} (${os}/${arch})..."

  local tmp_dir
  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' EXIT

  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "${tmp_dir}/${BINARY_NAME}"
  elif command -v wget >/dev/null 2>&1; then
    wget -q "$url" -O "${tmp_dir}/${BINARY_NAME}"
  else
    echo "Error: curl or wget required" >&2
    exit 1
  fi

  chmod +x "${tmp_dir}/${BINARY_NAME}"

  local install_dir="/usr/local/bin"
  if [ ! -w "$install_dir" ] 2>/dev/null; then
    sudo mkdir -p "$install_dir"
    sudo mv "${tmp_dir}/${BINARY_NAME}" "${install_dir}/${BINARY_NAME}"
  else
    mv "${tmp_dir}/${BINARY_NAME}" "${install_dir}/${BINARY_NAME}"
  fi

  echo "Installed ${BINARY_NAME} to ${install_dir}/${BINARY_NAME}"
  echo "Run '${BINARY_NAME} --help' to get started."
}

main "$@"