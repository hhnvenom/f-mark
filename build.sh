#!/usr/bin/env bash
# Builds distributable packages into dist/:
#   dist/fmark-windows-x64.zip   fmark.exe (Windows 10+, x64; also runs on ARM via emulation)
#   dist/fmark-macos.zip         fmark.app (macOS 11+, Intel + Apple Silicon)
#   dist/fmark-web.zip           static site (no server; data stays in the browser)
# The macOS package needs lipo/codesign/ditto, so run this on a Mac.
set -euo pipefail
cd "$(dirname "$0")"

VERSION="${VERSION:-$(date +%Y.%m.%d)}"
# GitHub repo whose Releases the app's download buttons point to.
export FMARK_REPO="${FMARK_REPO:-hhnvenom/f-mark}"
LDFLAGS="-s -w -X main.version=$VERSION"
OUT=dist
export CGO_ENABLED=0

echo "==> Giao diện"
(cd web && { npm ci --silent 2>/dev/null || npm install --silent; } && VITE_VERSION="$VERSION" npm run build --silent && VITE_VERSION="$VERSION" npm run build:web --silent)

echo "==> Kiểm thử"
go test ./...

rm -rf "$OUT" && mkdir -p "$OUT"

echo "==> Windows x64"
WIN="$OUT/fmark-windows-x64"
mkdir -p "$WIN"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$LDFLAGS" -o "$WIN/fmark.exe" .
cat > "$WIN/HUONG-DAN.txt" <<'EOF'
fmark - trình nhập điểm cho tệp .fg

CHẠY
  Bấm đúp fmark.exe. Trình duyệt tự mở trang ứng dụng.
  Cửa sổ đen (console) phải để mở trong lúc dùng; đóng nó hoặc bấm
  "Thoát ứng dụng" trong trang để tắt.

LẦN ĐẦU
  Windows có thể hiện "Windows protected your PC" vì ứng dụng chưa ký số:
  bấm "More info" rồi "Run anyway".

DỮ LIỆU
  - Bấm "Upload file .fg" để đưa tệp .fg vào app. App lưu bản sao để chỉnh sửa;
    tệp bạn chọn không bị thay đổi.
  - Bản sao và lịch sử phiên bản nằm trong thư mục fmark-data cạnh fmark.exe.
  - Bấm "Xuất file .fg" để lưu bản đã sửa ra nơi bạn chọn.
  - "Sao lưu" / "Khôi phục sao lưu" (trang File điểm) dùng chung với bản web.
  Sao chép cả thư mục là mang theo được toàn bộ dữ liệu.
  Hãy giải nén ra một thư mục thường (Desktop, Documents...), đừng chạy
  trực tiếp trong tệp .zip.
EOF
(cd "$OUT" && zip -qr "fmark-windows-x64.zip" "fmark-windows-x64")

echo "==> macOS (Intel + Apple Silicon)"
APP="$OUT/fmark-macos/fmark.app"
mkdir -p "$APP/Contents/MacOS"
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/fmark-arm64" .
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/fmark-amd64" .
lipo -create -output "$APP/Contents/MacOS/fmark" "$OUT/fmark-arm64" "$OUT/fmark-amd64"
rm "$OUT/fmark-arm64" "$OUT/fmark-amd64"
cat > "$APP/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>fmark</string>
  <key>CFBundleDisplayName</key><string>fmark</string>
  <key>CFBundleIdentifier</key><string>local.fmark.app</string>
  <key>CFBundleExecutable</key><string>fmark</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <!-- Background app: no Dock icon; it opens the browser and quits from the page. -->
  <key>LSUIElement</key><true/>
</dict>
</plist>
EOF
# Ad-hoc signature: required for Apple Silicon. Not a Developer ID, so
# Gatekeeper still asks the first time (see HUONG-DAN.txt).
codesign --force --deep --sign - "$APP"
cat > "$OUT/fmark-macos/HUONG-DAN.txt" <<'EOF'
fmark - trình nhập điểm cho tệp .fg

CÀI
  Kéo fmark.app vào thư mục Applications (hoặc để ở đâu cũng được).

CHẠY
  Bấm đúp fmark.app. Trình duyệt tự mở trang ứng dụng. Ứng dụng chạy nền,
  không có biểu tượng trên Dock; bấm "Thoát ứng dụng" trong trang để tắt.
  Bấm đúp lần nữa khi đang chạy sẽ mở lại trang.

LẦN ĐẦU
  macOS sẽ báo không mở được vì ứng dụng chưa được Apple xác thực:
  - Bấm "Done"/"OK", rồi vào System Settings > Privacy & Security,
    kéo xuống và bấm "Open Anyway" cạnh dòng nhắc tới fmark.
  - Hoặc trong Terminal:  xattr -dr com.apple.quarantine /Applications/fmark.app

DỮ LIỆU
  - Bấm "Upload file .fg" để đưa tệp .fg vào app. App lưu bản sao để chỉnh sửa;
    tệp bạn chọn không bị thay đổi.
  - Bản sao và lịch sử phiên bản nằm trong thư mục Documents/fmark.
  - Bấm "Xuất file .fg" để lưu bản đã sửa ra nơi bạn chọn.
  - "Sao lưu" / "Khôi phục sao lưu" (trang File điểm) dùng chung với bản web.
EOF
(cd "$OUT" && ditto -c -k --keepParent "fmark-macos" "fmark-macos.zip")

echo "==> Web (trang tĩnh)"
WEBOUT="$OUT/fmark-web"
cp -R web/dist-web "$WEBOUT"
cat > "$OUT/HUONG-DAN-HOST-WEB.txt" <<'TXT'
f-mark bản web - đưa lên host tĩnh

Thư mục fmark-web/ (hoặc fmark-web.zip) là toàn bộ trang: chỉ có HTML, CSS, JS.
Không có máy chủ, không có cơ sở dữ liệu: mọi xử lý chạy trong trình duyệt
của người dùng, dữ liệu lưu trong trình duyệt trên máy họ (IndexedDB).

Trang tự khai báo Content-Security-Policy "connect-src 'none'" (thẻ <meta>
trong index.html): trình duyệt chặn mọi kết nối mạng do trang tạo ra.
Tệp _headers gửi kèm chính sách đó dưới dạng HTTP header trên Cloudflare
Pages / Netlify (mạnh hơn thẻ meta, chặn cả việc nhúng trang vào iframe).

CÁCH 1 - Cloudflare Pages (khuyên dùng, nhận tệp _headers)
  dash.cloudflare.com > Workers & Pages > Create > Pages > Upload assets
  > kéo thả thư mục fmark-web > Deploy. Được địa chỉ dạng https://<ten>.pages.dev

CÁCH 2 - GitHub Pages
  Tạo repository, tải nội dung thư mục fmark-web lên nhánh main,
  Settings > Pages > Deploy from a branch > main / (root).
  (GitHub Pages bỏ qua _headers; chính sách vẫn có hiệu lực qua thẻ meta.)

CÁCH 3 - Netlify
  app.netlify.com/drop > kéo thả thư mục fmark-web.

LƯU Ý
  - Phải chạy qua https (các host trên đều có sẵn); mở trực tiếp index.html
    từ ổ đĩa sẽ không chạy.
  - Mỗi trình duyệt/máy có kho dữ liệu riêng. Dùng "Sao lưu" / "Khôi phục
    sao lưu" để chuyển dữ liệu giữa máy, hoặc sang bản desktop.
  - Xoá dữ liệu duyệt web (cookies & site data) của trang sẽ xoá dữ liệu app:
    hãy sao lưu định kỳ.
TXT
(cd "$OUT" && zip -qr "fmark-web.zip" "fmark-web")

echo
echo "Xong (phiên bản $VERSION):"
ls -lh "$OUT"/*.zip
