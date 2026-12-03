#!/usr/bin/env bash
# DRACOS cross-platform release builder.
#
# The default mode builds one target and embeds the already-exported frontend.
# `./build.sh --release` builds and packages all supported desktop/server targets.
#
# Environment variables:
#   DRACOS_TARGET_OS=linux             One target OS in single-target mode.
#   DRACOS_TARGET_ARCH=amd64           One target arch in single-target mode.
#   DRACOS_TARGETS=linux/amd64,...     Comma-separated targets for multi-target mode.
#   DRACOS_BUILD_VERSION=v0.3.3        Version embedded in the binary and archive name.
#   DRACOS_OUTPUT=/path/to/dracos       Explicit binary path in single-target mode.
#   DRACOS_OUTPUT_DIR=dist             Directory for default binary paths.
#   DRACOS_PACKAGE=1                   Create a zip archive for each target.
#   DRACOS_PACKAGE_DIR=dist            Directory for release archives.
#   DRACOS_COMPRESS=off                UPX mode: off, auto, or required.
#   DRACOS_UPX_ARGS="--best --lzma"    Arguments passed to UPX.
#   DRACOS_SKIP_FRONTEND=1             Reuse server/webui/dist (for CI artifact builds).
#   DRACOS_SKIP_NPM_CI=1               Skip npm ci while rebuilding the frontend.
#   DRACOS_GOSUMDB=sum.golang.org      Go checksum database.
set -euo pipefail

cd "$(cd "$(dirname "$0")" && pwd)"

# Accept historical build-variable names. DRACOS_* takes precedence.
for suffix in RELEASE COMPRESS PACKAGE TARGET_OS TARGET_ARCH TARGETS BUILD_VERSION OUTPUT OUTPUT_DIR PACKAGE_DIR UPX_ARGS SKIP_FRONTEND SKIP_NPM_CI GOSUMDB; do
  current="DRACOS_${suffix}"
  legacy="DRACOS_${suffix}"
  if [[ ! -v "$current" && -v "$legacy" ]]; then
    printf -v "$current" '%s' "${!legacy}"
  fi
done

info() { printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok() { printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[!]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Usage:
  ./build.sh                         Build for the current OS and architecture.
  ./build.sh --target linux/amd64   Build for a specified target.
  ./build.sh --release               Build and package all supported targets.

Options:
  --release              Build Linux, macOS, and Windows amd64/arm64 targets and create ZIP files.
  --target OS/ARCH       Select one target, e.g. windows/amd64.
  --upx                  Require UPX compression (may affect compatibility on some Linux systems).
  --no-compress          Skip UPX; strip with the Go linker and compress the ZIP only.
  --help                 Show this help.

Override the multi-target list with DRACOS_TARGETS, for example:
  DRACOS_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
EOF
}

RELEASE_TARGETS_DEFAULT="linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64"
DRACOS_RELEASE="${DRACOS_RELEASE:-0}"
DRACOS_COMPRESS="${DRACOS_COMPRESS:-off}"
DRACOS_PACKAGE="${DRACOS_PACKAGE:-0}"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --release)
      DRACOS_RELEASE=1
      DRACOS_PACKAGE=1
      shift
      ;;
    --target)
      [ "$#" -ge 2 ] || die "--target requires an OS/ARCH value."
      target_arg="$2"
      case "$target_arg" in
        */*)
          DRACOS_TARGET_OS="${target_arg%%/*}"
          DRACOS_TARGET_ARCH="${target_arg##*/}"
          DRACOS_TARGETS="$target_arg"
          ;;
        *) die "Target must be OS/ARCH, for example linux/amd64." ;;
      esac
      shift 2
      ;;
    --no-compress)
      DRACOS_COMPRESS=0
      shift
      ;;
    --upx)
      DRACOS_COMPRESS=required
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *) die "Unknown argument: $1 (use --help for usage)." ;;
  esac
done

command -v go >/dev/null 2>&1 || die "Go 1.26 or newer is required."

DRACOS_GOSUMDB="${DRACOS_GOSUMDB:-sum.golang.org}"
if [ -z "${DRACOS_BUILD_VERSION:-}" ]; then
  if command -v git >/dev/null 2>&1 && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    DRACOS_BUILD_VERSION="$(git describe --tags --always --dirty)"
  else
    DRACOS_BUILD_VERSION="dev"
  fi
fi
# Release tags are commonly passed as v0.3.3; keep the binary version consistent.
DRACOS_BUILD_VERSION="${DRACOS_BUILD_VERSION#v}"
DRACOS_OUTPUT_DIR="${DRACOS_OUTPUT_DIR:-dist}"
DRACOS_PACKAGE_DIR="${DRACOS_PACKAGE_DIR:-$DRACOS_OUTPUT_DIR}"
DRACOS_UPX_ARGS="${DRACOS_UPX_ARGS:---best --lzma}"

if [ "${DRACOS_RELEASE}" = "1" ]; then
  DRACOS_TARGETS="${DRACOS_TARGETS:-$RELEASE_TARGETS_DEFAULT}"
else
  DRACOS_TARGET_OS="${DRACOS_TARGET_OS:-$(GOSUMDB="$DRACOS_GOSUMDB" go env GOOS)}"
  DRACOS_TARGET_ARCH="${DRACOS_TARGET_ARCH:-$(GOSUMDB="$DRACOS_GOSUMDB" go env GOARCH)}"
  DRACOS_TARGETS="${DRACOS_TARGETS:-${DRACOS_TARGET_OS}/${DRACOS_TARGET_ARCH}}"
fi

if [ "${DRACOS_SKIP_FRONTEND:-0}" = "1" ]; then
  [ -d server/webui/dist ] || die "DRACOS_SKIP_FRONTEND=1 but server/webui/dist does not exist."
else
  command -v npm >/dev/null 2>&1 || die "npm was not found; building the static frontend requires Node.js/npm."
  command -v rsync >/dev/null 2>&1 || die "rsync was not found."
  info "Building static frontend assets."
  if [ "${DRACOS_SKIP_NPM_CI:-0}" != "1" ]; then
    (cd web && npm ci)
  fi
  (cd web && npm run build:static)
  info "Copying frontend assets to server/webui/dist."
  mkdir -p server/webui/dist
  rsync -a --delete web/out/ server/webui/dist/
fi

compress_binary() {
  binary="$1"
  goos="$2"
  case "$DRACOS_COMPRESS" in
    0|off|false|none)
      info "Skipping UPX: $binary"
      return 0
      ;;
    auto|required|true|1) ;;
    *) die "DRACOS_COMPRESS must be off, auto, or required." ;;
  esac

  if ! command -v upx >/dev/null 2>&1; then
    if [ "$DRACOS_COMPRESS" = "required" ]; then
      die "DRACOS_COMPRESS=required, but UPX was not found."
    fi
    warn "UPX was not found; keeping the linker-stripped binary: $binary"
    return 0
  fi

  before=$(wc -c < "$binary" | tr -d ' ')
  upx_args="$DRACOS_UPX_ARGS"
  [ "$goos" = "darwin" ] && upx_args="$upx_args --force-macos"
  # shellcheck disable=SC2086
  if ! upx $upx_args -- "$binary"; then
    if [ "$DRACOS_COMPRESS" = "required" ]; then
      die "UPX compression failed: $binary"
    fi
    warn "UPX does not support this target format; keeping the uncompressed binary: $binary"
    return 0
  fi
  after=$(wc -c < "$binary" | tr -d ' ')
  ok "UPX compression complete: $binary (${before} -> ${after} bytes)"
}

package_binary() {
  binary="$1"
  goos="$2"
  goarch="$3"
  package_name="dracos-${DRACOS_BUILD_VERSION}-${goos}-${goarch}"
  package_root="${DRACOS_PACKAGE_DIR}/${package_name}"
  archive="${DRACOS_PACKAGE_DIR}/${package_name}.zip"

  command -v zip >/dev/null 2>&1 || die "zip is required for packaging."
  rm -rf "$package_root" "$archive"
  mkdir -p "$package_root"
  cp "$binary" "$package_root/"
  # The supervisor script is the supported entry point. Include the script for
  # the target platform alongside the binary.
  if [ "$goos" = "windows" ]; then
    cp start.bat "$package_root/"
  else
    cp start.sh "$package_root/"
    chmod +x "$package_root/start.sh"
  fi
  cp -R skills "$package_root/"
  cp config.example.json "$package_root/"
  if [ -f README.md ]; then cp README.md "$package_root/"; fi
  if [ -f README_CN.md ]; then cp README_CN.md "$package_root/"; fi
  if [ -f README_VI.md ]; then cp README_VI.md "$package_root/"; fi
  (cd "$DRACOS_PACKAGE_DIR" && zip -q -r -9 "$(basename "$archive")" "$(basename "$package_root")")
  rm -rf "$package_root"
  ok "Release archive: $archive"
}

build_target() {
  target="$1"
  case "$target" in
    */*) ;;
    *) die "Invalid target: $target (expected OS/ARCH)." ;;
  esac
  goos="${target%%/*}"
  goarch="${target##*/}"
  case "$goos" in
    linux|darwin|windows) ;;
    *) die "Unsupported OS: $goos (supported: linux, darwin, windows)." ;;
  esac

  binary_name="dracos"
  [ "$goos" = "windows" ] && binary_name="dracos.exe"
  if [ -n "${DRACOS_OUTPUT:-}" ] && [ "$DRACOS_RELEASE" != "1" ]; then
    output="$DRACOS_OUTPUT"
  else
    output="${DRACOS_OUTPUT_DIR}/dracos-${goos}-${goarch}/${binary_name}"
  fi
  mkdir -p "$(dirname "$output")"

  info "Building ${goos}/${goarch}, version ${DRACOS_BUILD_VERSION}."
  GOSUMDB="$DRACOS_GOSUMDB" \
  CGO_ENABLED=0 \
  GOOS="$goos" \
  GOARCH="$goarch" \
  go build \
    -tags embedui \
    -trimpath \
    -ldflags "-s -w -buildid= -X main.version=${DRACOS_BUILD_VERSION}" \
    -o "$output" \
    ./cmd/dracos

  compress_binary "$output" "$goos"
  if command -v file >/dev/null 2>&1; then file "$output"; fi
  if [ "$DRACOS_PACKAGE" = "1" ]; then package_binary "$output" "$goos" "$goarch"; fi
  ok "Build complete: $output"
}

write_checksums() {
  [ "$DRACOS_PACKAGE" = "1" ] || return 0
  checksum_file="$DRACOS_PACKAGE_DIR/SHA256SUMS"
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$DRACOS_PACKAGE_DIR" && for archive in *.zip; do sha256sum "$archive"; done > "$(basename "$checksum_file")")
  elif command -v shasum >/dev/null 2>&1; then
    (cd "$DRACOS_PACKAGE_DIR" && for archive in *.zip; do shasum -a 256 "$archive"; done > "$(basename "$checksum_file")")
  else
    warn "Neither sha256sum nor shasum was found; skipping SHA256SUMS."
    return 0
  fi
  ok "Checksum file: $checksum_file"
}

mkdir -p "$DRACOS_OUTPUT_DIR"
if [ "$DRACOS_PACKAGE" = "1" ]; then mkdir -p "$DRACOS_PACKAGE_DIR"; fi

old_ifs="$IFS"
IFS=','
read -r -a targets <<< "$DRACOS_TARGETS"
IFS="$old_ifs"
[ "${#targets[@]}" -gt 0 ] || die "DRACOS_TARGETS cannot be empty."
for target in "${targets[@]}"; do
  target="${target//[[:space:]]/}"
  [ -n "$target" ] || continue
  build_target "$target"
done

if [ "$DRACOS_PACKAGE" = "1" ]; then
  write_checksums
  info "Release packages created in: $DRACOS_PACKAGE_DIR"
fi
