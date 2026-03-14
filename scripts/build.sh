#!/usr/bin/env bash
# build.sh — Build loglens binary for one or multiple platforms.
#
# Usage:
#   ./scripts/build.sh                          # current platform only
#   ./scripts/build.sh --all                    # all supported platforms
#   ./scripts/build.sh --platform linux/amd64
#   ./scripts/build.sh -v 1.2.3 --all           # override version
#   ./scripts/build.sh --version 1.2.3 --all

set -euo pipefail

APP="loglens"
OUT_DIR="bin"
VERSION="0.0.1"

# Parse -v/--version flag (may appear before or after other args)
REMAINING_ARGS=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    -v|--version)
      if [[ -z "${2:-}" ]]; then
        echo "Error: $1 requires a version string (e.g. 1.2.3)" >&2
        exit 1
      fi
      VERSION="$2"
      shift 2
      ;;
    *)
      REMAINING_ARGS+=("$1")
      shift
      ;;
  esac
done
set -- "${REMAINING_ARGS[@]+"${REMAINING_ARGS[@]}"}"

BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS="-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}"

# Supported cross-compile targets
PLATFORMS=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
)

mkdir -p "${OUT_DIR}"

build_target() {
  local os="$1"
  local arch="$2"
  local ext=""
  [[ "$os" == "windows" ]] && ext=".exe"

  local out="${OUT_DIR}/${APP}-${os}-${arch}-${VERSION}${ext}"
  echo "  building ${out}..."
  GOOS="$os" GOARCH="$arch" go build -ldflags "${LDFLAGS}" -o "${out}" .
}

case "${1:-}" in
  --all)
    echo "Building all platforms (version: ${VERSION})..."
    for platform in "${PLATFORMS[@]}"; do
      IFS='/' read -r os arch <<< "$platform"
      build_target "$os" "$arch"
    done
    ;;

  --platform)
    if [[ -z "${2:-}" ]]; then
      echo "Error: --platform requires an argument (e.g. linux/amd64)" >&2
      exit 1
    fi
    IFS='/' read -r os arch <<< "$2"
    echo "Building ${os}/${arch} (version: ${VERSION})..."
    build_target "$os" "$arch"
    ;;

  "")
    # Default: current platform
    os=$(go env GOOS)
    arch=$(go env GOARCH)
    echo "Building ${os}/${arch} (version: ${VERSION})..."
    build_target "$os" "$arch"
    ;;

  *)
    echo "Usage: $0 [--all | --platform <os/arch>]" >&2
    exit 1
    ;;
esac

echo ""
echo "Done. Output in ./${OUT_DIR}/"
ls -lh "${OUT_DIR}/"
