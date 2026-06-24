#!/usr/bin/env bash
set -euo pipefail

VERSION=${1:-dev}
OUTPUT_DIR="dist"

echo "Building RideClaw CLI v${VERSION}..."
mkdir -p "$OUTPUT_DIR"

platforms=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
)

for platform in "${platforms[@]}"; do
  GOOS_VALUE=${platform%/*}
  GOARCH_VALUE=${platform#*/}
  output="$OUTPUT_DIR/rideclaw-$GOOS_VALUE-$GOARCH_VALUE"

  if [ "$GOOS_VALUE" = "windows" ]; then
    output="$output.exe"
  fi

  echo "  Building $GOOS_VALUE/$GOARCH_VALUE..."
  GOOS=$GOOS_VALUE GOARCH=$GOARCH_VALUE go build \
    -ldflags "-X main.Version=$VERSION -s -w" \
    -o "$output" \
    cmd/rideclaw/main.go
done

cd "$OUTPUT_DIR"
sha256sum rideclaw-* > checksums.txt
cd - >/dev/null

echo "Build complete: $OUTPUT_DIR/"
ls -lh "$OUTPUT_DIR"
