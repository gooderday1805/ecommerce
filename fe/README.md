# Frontend – KeyLab

React 19 + Vite 8 + TypeScript + React Router. Không dùng thư viện UI; toàn bộ style ở `src/styles.css` (tự đổi light/dark theo hệ điều hành).

## Chạy dev

```bash
npm install
npm run dev          # http://localhost:3000, /api được proxy sang http://localhost:5000
# BE chạy ở chỗ khác:  API_TARGET=http://<host>:5000 npm run dev
```

## Lệnh

| Lệnh | Việc |
|---|---|
| `npm run dev` | Dev server có hot reload |
| `npm run build` | Type-check + build ra `dist/` (file tĩnh) |
| `npm run lint` | oxlint |
| `npm run preview` | Xem thử bản build |

## Cấu trúc

```
src/
├── main.tsx              # router
├── styles.css
├── lib/
│   ├── api.ts            # gọi /api, kiểu dữ liệu, map error.code → câu tiếng Việt
│   ├── cart.tsx          # giỏ hàng (localStorage)
│   ├── toast.tsx         # thông báo
│   ├── useAsync.ts       # hook tải dữ liệu (loading / error / reload)
│   └── format.ts         # tiền VND, nhãn trạng thái
├── components/           # Layout (header, footer hiện version), ui.tsx
└── pages/                # Home, ProductDetail, Cart, Checkout, Orders, AdminProducts, AdminOrders
```

| Trang | Đường dẫn |
|---|---|
| Danh sách + lọc + tìm | `/` (`?category=&q=&page=`) |
| Chi tiết | `/products/:id` |
| Giỏ hàng | `/cart` |
| Đặt hàng | `/checkout` |
| Tra cứu đơn | `/orders`, `/orders/:code` |
| Quản trị | `/admin/products`, `/admin/orders` |

## Docker

```bash
docker build -t keylab-fe .
docker run --rm -p 3000:8080 keylab-fe                               # proxy /api -> http://be:5000
docker run --rm -p 3000:8080 -e API_UPSTREAM=http://host:5000 keylab-fe  # đổi backend, không build lại
```

- Multi-stage: `node:22-alpine` build → `nginxinc/nginx-unprivileged` (uid 101, cổng **8080**).
- `nginx.conf` là template (envsubst lúc container khởi động): SPA fallback, proxy `/api/` kèm
  `X-Request-Id`/`Host`/`X-Forwarded-For`, cache 1 năm cho `/assets/*`, không cache `index.html`,
  `/healthz` của riêng Nginx, gzip, header bảo mật.
- Nginx resolve tên `be` lúc chạy (resolver lấy từ `/etc/resolv.conf`), nên BE restart đổi IP
  hoặc chưa lên khi FE khởi động thì FE vẫn chạy, chỉ trả 502 cho `/api` tới khi BE sống lại.

## Quy ước quan trọng cho phần triển khai

- FE **chỉ** gọi đường dẫn tương đối `/api/...`. Không có URL backend hay secret nào trong code, nên **một bản build dùng được cho mọi môi trường**.
- Ai đứng trước FE (Vite khi dev, Nginx/Ingress khi chạy thật) phải chuyển `/api/*` sang backend.
- Đây là SPA: mọi đường dẫn không phải file tĩnh (vd `/orders/KB-...`) phải trả về `index.html`.
- Footer gọi `/api/version` → hiện phiên bản và commit backend đang chạy, chấm xanh/đỏ theo trạng thái API.
