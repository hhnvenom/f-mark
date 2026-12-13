# f-mark

Quản lý và nhập điểm cho file `.fg` (thay thế Fuge) — BM CNTT, FPOLY Đà Nẵng.

Một giao diện (Svelte), hai bản:

| Bản | Dữ liệu nằm ở | Build |
|---|---|---|
| **Web** (trang tĩnh) | Trình duyệt trên máy người dùng (IndexedDB). CSP `connect-src 'none'`: trang không thể gửi dữ liệu đi. | `cd web && npm run build:web` → `web/dist-web/` |
| **Desktop** Windows/macOS | Thư mục `fmark-data` cạnh ứng dụng. CSP `connect-src 'self'` (chỉ app trên máy này). | `./build.sh` → `dist/` |

Hai bản dùng chung tệp sao lưu (trang **File điểm › Sao lưu / Khôi phục sao lưu**).

## Phát hành

```sh
git tag v2026.12.13 && git push origin v2026.12.13
```

GitHub Actions (`.github/workflows/release.yml`) sẽ build cả ba bản, tạo **Release**
đính kèm `fmark-windows-x64.zip`, `fmark-macos.zip`, `fmark-web.zip`, và đưa bản web lên
**GitHub Pages**. Nút "Tải cho macOS / Windows" trong app luôn trỏ tới bản mới nhất:
`https://github.com/<owner>/<repo>/releases/latest/download/…`.

Lần đầu: **Settings › Pages › Source: GitHub Actions**.

File build (`dist/`, `web/dist*`) không commit vào repo — chúng nằm ở Releases.

## Phát triển

```sh
cd web && npm install
npm run dev          # giao diện desktop, cần ./fmark chạy ở cổng 3210
npm run dev:web      # giao diện bản web (dữ liệu trong trình duyệt)
go test ./...
```

Build thủ công có nút tải: `FMARK_REPO=<owner>/<repo> ./build.sh`.
