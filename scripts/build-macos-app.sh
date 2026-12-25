#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="FF Intelligent"
BIN_NAME="ff-intelligent"
BUNDLE_ID="com.ffintelligent.app"
VERSION="${APP_VERSION:-0.2.0-alpha}"
ARCH="${GOARCH:-$(uname -m)}"
if [[ "$ARCH" == "x86_64" ]]; then
  ARCH="amd64"
fi

DIST_DIR="$ROOT_DIR/dist"
APP_DIR="$DIST_DIR/${APP_NAME}.app"
CONTENTS_DIR="$APP_DIR/Contents"
MACOS_DIR="$CONTENTS_DIR/MacOS"
RES_DIR="$CONTENTS_DIR/Resources"

echo "==> Building ${BIN_NAME} (darwin/${ARCH}, CGO_ENABLED=0)..."
rm -rf "$APP_DIR"
mkdir -p "$MACOS_DIR" "$RES_DIR"
CGO_ENABLED=0 GOOS=darwin GOARCH="$ARCH" go build -trimpath -ldflags="-s -w" -o "$MACOS_DIR/$BIN_NAME" ./cmd/ff-intelligent
chmod +x "$MACOS_DIR/$BIN_NAME"

echo "==> Generating macOS AppIcon.icns (pure Go stdlib)..."
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT
ICONSET_DIR="$TMP_DIR/AppIcon.iconset"
mkdir -p "$ICONSET_DIR"
BASE_PNG="$TMP_DIR/icon_1024.png"

cat > "$TMP_DIR/genicon.go" << 'GOEOF'
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func roundedRectSDF(px, py, cx, cy, hx, hy, r float64) float64 {
	dx := math.Abs(px-cx) - (hx - r)
	dy := math.Abs(py-cy) - (hy - r)
	return math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
}

func pointInTri(px, py, x1, y1, x2, y2, x3, y3 float64) bool {
	d1 := (px-x2)*(y1-y2) - (x1-x2)*(py-y2)
	d2 := (px-x3)*(y2-y3) - (x2-x3)*(py-y3)
	d3 := (px-x1)*(y3-y1) - (x3-x1)*(py-y1)
	hasNeg := (d1 < 0) || (d2 < 0) || (d3 < 0)
	hasPos := (d1 > 0) || (d2 > 0) || (d3 > 0)
	return !(hasNeg && hasPos)
}

func blend(dst, src color.NRGBA) color.NRGBA {
	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outA := sa + da*(1-sa)
	if outA <= 0 {
		return color.NRGBA{}
	}
	r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
	return color.NRGBA{
		R: uint8(math.Round(r)),
		G: uint8(math.Round(g)),
		B: uint8(math.Round(b)),
		A: uint8(math.Round(outA * 255)),
	}
}

func main() {
	const size = 1024
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const margin = 84.0
	const half = (size - 2*margin) / 2.0
	const center = size / 2.0
	const radius = 205.0

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			d := roundedRectSDF(fx, fy, center, center, half, half, radius)
			if d > 1.5 {
				continue
			}
			alpha := 1.0
			if d > -1.5 {
				alpha = math.Max(0, math.Min(1, (1.5-d)/3.0))
			}

			t := math.Max(0, math.Min(1, (fy-margin)/(size-2*margin)))
			bg := color.NRGBA{
				R: uint8(22 + 24*t),
				G: uint8(32 + 68*t),
				B: uint8(66 + 172*t),
				A: uint8(math.Round(alpha * 255)),
			}

			// Subtle inner rim highlight
			if d > -8 && d < -1.5 {
				bg = blend(bg, color.NRGBA{R: 255, G: 255, B: 255, A: 38})
			}

			// Fast-forward double chevrons
			cy := center - 24.0
			if pointInTri(fx, fy, center-215, cy-175, center-15, cy, center-215, cy+175) {
				bg = blend(bg, color.NRGBA{R: 147, G: 197, B: 253, A: 220})
			}
			if pointInTri(fx, fy, center-10, cy-175, center+215, cy, center-10, cy+175) {
				bg = blend(bg, color.NRGBA{R: 255, G: 255, B: 255, A: 248})
			}

			// Progress pill bar below chevrons
			if roundedRectSDF(fx, fy, center, cy+235, 175, 18, 18) <= 0 {
				bg = blend(bg, color.NRGBA{R: 96, G: 165, B: 250, A: 190})
			}
			if roundedRectSDF(fx, fy, center-62, cy+235, 113, 18, 18) <= 0 {
				bg = blend(bg, color.NRGBA{R: 255, G: 255, B: 255, A: 240})
			}

			img.SetNRGBA(x, y, bg)
		}
	}

	f, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
GOEOF

go run "$TMP_DIR/genicon.go" "$BASE_PNG"

for sz in 16 32 128 256 512; do
  sips -s format png -z "$sz" "$sz" "$BASE_PNG" --out "$ICONSET_DIR/icon_${sz}x${sz}.png" >/dev/null
  sz2=$((sz * 2))
  sips -s format png -z "$sz2" "$sz2" "$BASE_PNG" --out "$ICONSET_DIR/icon_${sz}x${sz}@2x.png" >/dev/null
done
if ! iconutil -c icns "$ICONSET_DIR" -o "$RES_DIR/AppIcon.icns" 2>/dev/null; then
  cat > "$TMP_DIR/packicns.go" << 'ICNSEO'
package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
)

func main() {
	iconsetDir := os.Args[1]
	outPath := os.Args[2]
	entries := []struct {
		tag  string
		file string
	}{
		{"icp4", "icon_16x16.png"},
		{"icp5", "icon_32x32.png"},
		{"icp6", "icon_32x32@2x.png"},
		{"ic07", "icon_128x128.png"},
		{"ic08", "icon_256x256.png"},
		{"ic09", "icon_512x512.png"},
		{"ic10", "icon_512x512@2x.png"},
	}
	var body bytes.Buffer
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(iconsetDir, e.file))
		if err != nil {
			continue
		}
		body.WriteString(e.tag)
		_ = binary.Write(&body, binary.BigEndian, uint32(8+len(data)))
		body.Write(data)
	}
	var out bytes.Buffer
	out.WriteString("icns")
	_ = binary.Write(&out, binary.BigEndian, uint32(8+body.Len()))
	out.Write(body.Bytes())
	if err := os.WriteFile(outPath, out.Bytes(), 0o644); err != nil {
		panic(err)
	}
}
ICNSEO
  go run "$TMP_DIR/packicns.go" "$ICONSET_DIR" "$RES_DIR/AppIcon.icns"
fi

echo "==> Writing Contents/Info.plist..."
cat > "$CONTENTS_DIR/Info.plist" << PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>${APP_NAME}</string>
  <key>CFBundleExecutable</key>
  <string>${BIN_NAME}</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>CFBundleIdentifier</key>
  <string>${BUNDLE_ID}</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>${APP_NAME}</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>${VERSION}</string>
  <key>CFBundleVersion</key>
  <string>${VERSION}</string>
  <key>LSMinimumSystemVersion</key>
  <string>12.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>NSSupportsAutomaticGraphicsSwitching</key>
  <true/>
  <key>CFBundleDocumentTypes</key>
  <array>
    <dict>
      <key>CFBundleTypeName</key>
      <string>Media File</string>
      <key>CFBundleTypeRole</key>
      <string>Viewer</string>
      <key>LSItemContentTypes</key>
      <array>
        <string>public.movie</string>
        <string>public.audio</string>
      </array>
    </dict>
  </array>
</dict>
</plist>
PLIST

echo "==> Ad-hoc signing ${APP_DIR}..."
codesign --force --deep --sign - "$APP_DIR"
codesign --verify --deep --strict "$APP_DIR"

echo "==> Built successfully: ${APP_DIR}"
du -sh "$APP_DIR"
