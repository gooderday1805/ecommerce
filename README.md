# ⌨️ Keyboard Shop – Web bán bàn phím (app cho đồ án DevOps)

Web ecommerce nhỏ bán bàn phím cơ, switch và keycap. App chỉ cần **đủ nghiệp vụ để demo**. Trọng tâm của đồ án là phần DevOps quanh app: CI/CD, container, Kubernetes, giám sát và AIOps.

| Thành phần | Công nghệ | Cổng |
|---|---|---|
| Frontend (`fe/`) | React 19 + Vite + TypeScript + React Router, chạy bằng Nginx | 3000 |
| Backend (`be/`) | Go 1.23+ (`net/http`/chi, `database/sql` + `go-sql-driver/mysql`, `go-redis`, `prometheus/client_golang`) | 5000 |
| Database | MySQL 8.4 (LTS) | 3306 |
| Cache | Redis 7 | 6379 |

> Việc DevOps cần tự làm: xem [DEVOPS-TODO.md](DEVOPS-TODO.md).

> **Không làm:** đăng ký/đăng nhập khách hàng, thanh toán online, upload ảnh (ảnh dùng URL).
> Đăng nhập admin là task mở rộng (xem cuối file).

---

## 1. Chức năng

| Mã | Chức năng | Người dùng |
|---|---|---|
| F1 | Xem danh sách sản phẩm, lọc theo loại (`keyboard`, `switch`, `keycap`), tìm theo tên | Khách |
| F2 | Xem chi tiết sản phẩm | Khách |
| F3 | Giỏ hàng (lưu ở `localStorage` phía FE) → đặt hàng: nhập tên, SĐT, địa chỉ | Khách |
| F4 | Tra cứu đơn theo mã đơn, xem trạng thái | Khách |
| F5 | Quản trị: thêm, sửa, xóa sản phẩm; xem tất cả đơn; đổi trạng thái đơn | Admin |

Trạng thái đơn: `PENDING` → `CONFIRMED` → `SHIPPING` → `DONE`. Có thể sang `CANCELLED` từ `PENDING` hoặc `CONFIRMED`; khi hủy thì hoàn lại kho.

---

## 2. Kiến trúc

```
Browser ──► Nginx (fe:3000) ──/api/*──► be (Go :5000) ──► MySQL
                │                            │
                └─ file tĩnh React           └──► Redis (cache danh sách sản phẩm)
```

- FE luôn gọi API bằng **đường dẫn tương đối `/api/...`**. Nginx (local) hoặc Ingress (K8s) chuyển tiếp sang BE, nên FE không cần biết địa chỉ BE.
- Redis **chỉ là cache**. Redis chết thì BE vẫn đọc thẳng từ DB, web chậm hơn nhưng không sập.

---

## 3. Dữ liệu (MySQL)

```sql
-- Charset utf8mb4 để lưu tiếng Việt và emoji
CREATE TABLE products (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name        VARCHAR(200) NOT NULL,
  category    ENUM('keyboard','switch','keycap') NOT NULL,
  brand       VARCHAR(100),
  description TEXT,
  price       BIGINT UNSIGNED NOT NULL,                  -- VND, số nguyên
  stock       INT UNSIGNED    NOT NULL,
  image_url   VARCHAR(500),
  created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_products_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE orders (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  code           VARCHAR(20)  NOT NULL UNIQUE,           -- vd: KB-20261124-1A2B3C4D (ngày + 8 ký tự hex ngẫu nhiên)
  customer_name  VARCHAR(100) NOT NULL,
  phone          VARCHAR(20)  NOT NULL,
  address        TEXT         NOT NULL,
  total          BIGINT UNSIGNED NOT NULL,
  status         ENUM('PENDING','CONFIRMED','SHIPPING','DONE','CANCELLED') NOT NULL DEFAULT 'PENDING',
  created_at     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_orders_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_items (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  order_id     BIGINT UNSIGNED NOT NULL,
  product_id   BIGINT UNSIGNED NOT NULL,
  product_name VARCHAR(200) NOT NULL,                    -- chụp lại lúc mua
  unit_price   BIGINT UNSIGNED NOT NULL,
  quantity     INT UNSIGNED    NOT NULL CHECK (quantity > 0),
  CONSTRAINT fk_items_order   FOREIGN KEY (order_id)   REFERENCES orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_items_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

> `stock` là `UNSIGNED` nên MySQL tự chặn tồn kho âm. Dù vậy vẫn phải trừ kho có điều kiện (mục 4.3).

Migration dùng `golang-migrate` (driver `mysql`), file nằm ở `be/migrations/`. Migration chạy **thành bước riêng**: service `migrate` trong compose, hoặc Job/initContainer trên K8s. Không tự migrate khi app khởi động, vì nhiều replica sẽ chạy chồng nhau. Có file seed khoảng 10 sản phẩm mẫu.

---

## 4. API

### 4.1 Quy ước chung

- Base path: `/api`. JSON dùng `snake_case`. Tiền là số nguyên VND.
- Thành công: trả thẳng object hoặc mảng.
  Danh sách có phân trang: `{ "items": [...], "total": 42, "page": 1, "size": 20 }`.
- Lỗi luôn theo một khuôn:
  ```json
  { "error": { "code": "OUT_OF_STOCK", "message": "Sản phẩm X không đủ hàng" }, "request_id": "..." }
  ```

| HTTP | `code` | Khi nào |
|---|---|---|
| 400 | `VALIDATION_ERROR` | Thiếu trường, sai kiểu, số lượng ≤ 0… |
| 404 | `NOT_FOUND` | Không có sản phẩm hoặc đơn |
| 409 | `OUT_OF_STOCK` | Đặt vượt tồn kho |
| 409 | `INVALID_STATUS` | Chuyển trạng thái đơn không hợp lệ |
| 409 | `PRODUCT_IN_USE` | Xóa sản phẩm đã có trong đơn |
| 500 | `INTERNAL_ERROR` | Lỗi khác, kể cả lỗi giả do `FAIL_RATE` |

### 4.2 Sản phẩm

| Method | Path | Mô tả |
|---|---|---|
| GET | `/api/products?category=&q=&page=1&size=20` | Danh sách, có lọc và tìm. **Có cache Redis 30s** |
| GET | `/api/products/{id}` | Chi tiết |
| POST | `/api/products` | Thêm *(admin)* |
| PUT | `/api/products/{id}` | Sửa *(admin)* |
| DELETE | `/api/products/{id}` | Xóa *(admin)*, trả `204`. Sản phẩm đã có trong đơn thì trả `409 PRODUCT_IN_USE` |

Mọi API ghi đều **xóa cache** `products:*`.

Body POST/PUT:
```json
{ "name": "Keychron K8 Pro", "category": "keyboard", "brand": "Keychron",
  "description": "TKL, hot-swap", "price": 2490000, "stock": 15,
  "image_url": "https://..." }
```

### 4.3 Đơn hàng

| Method | Path | Mô tả |
|---|---|---|
| POST | `/api/orders` | Tạo đơn từ giỏ hàng |
| GET | `/api/orders/{code}` | Khách tra cứu đơn theo mã |
| GET | `/api/orders?status=&page=` | Danh sách đơn *(admin)* |
| PATCH | `/api/orders/{code}/status` | Đổi trạng thái *(admin)*: `{ "status": "CONFIRMED" }` |

Body POST `/api/orders`:
```json
{ "customer_name": "Nguyễn Văn A", "phone": "0901234567", "address": "HCM",
  "items": [ { "product_id": 1, "quantity": 2 }, { "product_id": 5, "quantity": 1 } ] }
```
Kết quả `201`: đơn đầy đủ gồm `code`, `items`, `total`, `status`.

**Luật tạo đơn** (bắt buộc làm đúng, có test):
1. Mở transaction (InnoDB). Sắp các item theo `product_id` tăng dần để tránh deadlock khi hai đơn cùng chứa nhiều sản phẩm.
2. Với từng item, trừ kho bằng **một câu lệnh có điều kiện**:
   ```sql
   UPDATE products SET stock = stock - ?
   WHERE id = ? AND stock >= ?;
   ```
   Kiểm tra `RowsAffected()`. Nếu bằng `0` thì `ROLLBACK` và trả `409 OUT_OF_STOCK`, hoặc `404` nếu sản phẩm không tồn tại.
   Sau đó, **trong cùng transaction**, đọc giá và tên để ghi vào đơn (MySQL không có `RETURNING`):
   ```sql
   SELECT name, price FROM products WHERE id = ?;
   ```
   Không đọc tồn kho rồi mới trừ, vì hai người đặt cùng lúc sẽ cùng thấy đủ hàng.
3. Insert `orders` và `order_items`. **Giá lấy từ DB, không tin giá FE gửi lên.**
4. `COMMIT`, xóa cache sản phẩm, tăng metric `orders_created_total`.

### 4.4 Vận hành (để ghép vào phần DevOps)

| Path | Mô tả | Dùng ở |
|---|---|---|
| GET `/health` | Liveness: luôn `200 {"status":"ok"}` nếu process sống | K8s livenessProbe |
| GET `/ready` | Readiness: ping DB, lỗi thì `503`. Redis lỗi chỉ ghi `degraded`, vẫn `200` | K8s readinessProbe |
| GET `/metrics` | Prometheus | Prometheus/Grafana |
| GET `/api/version` | `{ "version": "<APP_VERSION>", "commit": "<GIT_SHA>" }` | Footer FE, kiểm tra bản đang chạy |

---

## 5. Yêu cầu vận hành cho BE

**Biến môi trường** (không hardcode):

| Biến | Mặc định | Ghi chú |
|---|---|---|
| `PORT` | `5000` | |
| `DATABASE_URL` | – | DSN của go-sql-driver: `shop:pass@tcp(mysql:3306)/shop?parseTime=true&charset=utf8mb4&loc=UTC`. **Bắt buộc có `parseTime=true`**, thiếu thì không scan được cột DATETIME |
| `REDIS_HOST` / `REDIS_PORT` | `redis` / `6379` | |
| `CACHE_TTL_SECONDS` | `30` | |
| `APP_VERSION` | `dev` | CI gắn tag image vào đây |
| `LOG_LEVEL` | `info` | |
| `FAIL_RATE` | `0` | 0–1. Tỉ lệ request `/api/*` trả 500 giả, dùng để demo alert/rollback |
| `SLOW_MS` | `0` | Thêm độ trễ cho mỗi request `/api/*` |

**Metrics** (tên cố định, phần giám sát và AIOps dùng):
- `http_requests_total{method,route,status}`
- `http_request_duration_seconds{method,route}` (histogram)
- `orders_created_total`
- `cache_requests_total{result="hit|miss|error"}`
- `app_info{version}` = 1

**Log:** JSON một dòng mỗi request ra stdout (`log/slog`), gồm `time, level, msg, method, path, status, duration_ms, request_id`. `request_id` lấy từ header `X-Request-Id`, nếu không có thì tự sinh, và trả lại trong response header.

**Khác:** tắt êm khi nhận SIGTERM (`server.Shutdown`, chờ tối đa 10s); CORS không cần vì đi chung domain; unit test chạy bằng `go test ./...`, coverage ≥ 70% ở phần service.

---

## 6. Frontend (vibe code)

Các trang: `/` (danh sách + lọc), `/products/:id`, `/cart`, `/checkout`, `/orders/:code` (tra cứu), `/admin/products`, `/admin/orders`.

Ràng buộc khi review code AI sinh ra:
1. Chỉ gọi `fetch('/api/...')`, **không** hardcode `localhost:5000`.
2. Không có secret hay URL môi trường trong code; build một lần, chạy ở mọi môi trường.
3. Hiển thị đúng thông báo theo `error.code` (`OUT_OF_STOCK` → "Không đủ hàng"…).
4. Footer gọi `/api/version` để hiện phiên bản.
5. Có trạng thái loading/lỗi khi API chết (503/500), không trắng trang.
6. Format tiền VND: `toLocaleString('vi-VN')`.
7. Build ra file tĩnh `dist/` → Nginx serve + `proxy_pass /api` → `be:5000`.

---

## 7. Cấu trúc thư mục

```
keyboard_ecommerce/
├── be/
│   ├── cmd/server/main.go
│   ├── internal/{config,handler,service,repository,cache,middleware,metrics}/
│   ├── migrations/            # 0001_init.up.sql, 0002_seed.up.sql ...
│   ├── Dockerfile             # multi-stage → distroless/alpine, non-root
│   └── go.mod
├── fe/
│   ├── src/ ...
│   ├── nginx.conf
│   └── Dockerfile             # node build → nginx (bản cụ thể), non-root
├── docker-compose.yml         # mysql, redis, migrate, be, fe
└── README.md
```

Chạy local (cần **Docker Compose v2**, tức lệnh `docker compose`; bản `docker-compose` 1.x không hỗ trợ `service_completed_successfully`):
```bash
docker compose up --build
# web:  http://localhost:3000   (khi đã bật service fe)
# api:  http://localhost:5000/api/products
```

Chạy BE không cần Docker (MySQL và Redis đã chạy sẵn):
```bash
cd be
DATABASE_URL='shop:shop_pass@tcp(localhost:3306)/shop' REDIS_HOST=localhost go run ./cmd/server
go test ./... -cover
```

---

## 8. Checklist "xong Stage 1"

- [ ] `docker compose up --build` chạy được, mở web xem sản phẩm, đặt hàng được
- [ ] Đặt vượt tồn kho → web báo "Không đủ hàng" (409)
- [ ] Hai request đặt cùng lúc món cuối cùng → chỉ một đơn thành công
- [ ] Tắt Redis → web vẫn chạy; tắt MySQL → `/ready` trả 503
- [ ] `/metrics` có đủ 5 metric ở mục 5
- [ ] Đặt `FAIL_RATE=0.3` → khoảng 30% request lỗi 500
- [ ] Log ra JSON, có `request_id`
- [ ] `go test ./...` pass, coverage ≥ 70%
- [ ] Image BE < 30MB, chạy user non-root

## 9. Mở rộng (nếu còn thời gian)

- **Đăng nhập admin:** `POST /api/auth/login` trả JWT, bảo vệ API admin. Mật khẩu và khóa JWT đọc từ env, sau này đưa vào Secret/Vault, dùng làm ví dụ đổi secret.
- **Worker:** đơn mới đẩy vào Redis queue; worker tự chuyển `PENDING` → `CONFIRMED`; thêm metric `queue_length`.
# ecommerce
