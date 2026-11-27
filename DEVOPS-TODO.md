# DevOps – việc để tự làm

App (FE + BE) đã chạy được. File này chỉ ghi **yêu cầu, gợi ý và cách kiểm tra**, không có lời giải: phần DevOps để bạn tự làm cho quen tay.
Làm theo thứ tự. Mỗi task có mục **Xong khi** để tự đánh dấu.

> Đã có sẵn để tham khảo: [be/Dockerfile](be/Dockerfile) và [docker-compose.yml](docker-compose.yml) (mysql, redis, migrate, be).
> Muốn luyện kỹ thì xóa đi tự viết lại, rồi so với bản cũ.

---

## Giai đoạn 1 – Container (Coursera course 3: Docker)

### D1. Cài công cụ
- Docker Compose **v2** (lệnh `docker compose`). Máy đang có `docker-compose` 1.25, bản này quá cũ: không hiểu `service_completed_successfully`.
- (Nên có) Docker buildx, để bật BuildKit build nhanh hơn.

**Xong khi:** `docker compose version` in ra v2.x.

### D2. Dockerfile cho frontend (`fe/Dockerfile`)
Yêu cầu:
- Multi-stage: stage 1 dùng image Node để `npm ci` + `npm run build`; stage 2 chỉ chứa Nginx + thư mục `dist/`.
- Chép `package.json` + `package-lock.json` và cài trước, rồi mới chép code, để tận dụng cache layer.
- Chạy **non-root**, lắng nghe cổng **8080** (user thường không bind được cổng < 1024).
  Gợi ý: tìm image `nginxinc/nginx-unprivileged`.
- Ghim phiên bản image cụ thể (vd `node:22.x-alpine`), **không** dùng `latest`.
- Thêm `fe/.dockerignore` (ít nhất bỏ `node_modules`, `dist`).

**Xong khi:** `docker build -t keylab-fe ./fe` chạy được; image < 60MB; `docker run --rm keylab-fe id` không phải root.

### D3. Cấu hình Nginx (`fe/nginx.conf`)
Yêu cầu:
1. Serve file tĩnh trong `dist/`.
2. **SPA fallback:** đường dẫn không tồn tại thì trả `index.html` (gợi ý: `try_files`). Thử F5 ở `/orders/KB-...` mà ra 404 là chưa đúng.
3. **Proxy** `/api/` sang `http://be:5000`, chuyển tiếp header `X-Request-Id` (nếu có), `Host`, `X-Forwarded-For`.
4. Cache lâu cho `/assets/*` (tên file có hash), **không** cache `index.html`.
5. Endpoint `/healthz` của chính Nginx trả 200 (để probe FE mà không phụ thuộc BE).
6. (Cộng điểm) Bật gzip; thêm header bảo mật: `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`.

**Xong khi:** mở `http://localhost:3000/orders/abc` không bị 404 của Nginx; tab Network thấy `/api/products` trả 200.

### D4. Thêm `fe` vào `docker-compose.yml`
- Bỏ comment service `fe`, map cổng `3000:8080`, `depends_on: be`.
- Thêm healthcheck cho `fe`.

**Xong khi:** `docker compose up --build` → mở http://localhost:3000, đặt hàng được, footer hiện `vlocal` chấm xanh.

### D5. Thử sự cố bằng compose (chụp màn hình lại để làm báo cáo)
| Thử | Mong đợi |
|---|---|
| `docker compose stop redis` | Web vẫn chạy, `/ready` → `degraded` |
| `docker compose stop mysql` | Web báo lỗi thân thiện; `/ready` → 503 |
| `docker compose stop be` | Footer chấm đỏ "API không phản hồi"; trang hiện lỗi + nút Thử lại, không trắng trang |
| Đặt `FAIL_RATE=0.3` cho `be` rồi `up -d` | ~30% request lỗi, toast hiện `request_id` |
| `SLOW_MS=2000` | Trang tải chậm, hiện spinner |
| `docker compose restart be` khi đang có tải | Log BE có `shutting down` → `server stopped` |

### D6. Biến môi trường và secret
- Chuyển mật khẩu MySQL trong compose ra file `.env` (thêm `.env` vào `.gitignore`, commit `.env.example`).

**Xong khi:** `git grep shop_pass` không còn ra file nào ngoài `.env.example`.

---

## Giai đoạn 2 – Git và CI (Coursera course 2)

### D7. Repo và quy trình
- `git init`, tạo `.gitignore` ở root, đẩy lên GitHub.
- Bảo vệ nhánh `main`: bắt buộc qua Pull Request, CI phải pass.

### D8. Pipeline CI (Jenkins hoặc GitHub Actions, theo hướng nhóm chốt)
Các stage tối thiểu:
1. **BE:** `go vet ./...` → `go test ./... -coverprofile` (fail nếu coverage `internal/service` < 70%).
2. **FE:** `npm ci` → `npm run lint` → `npm run build`.
3. **Quét code:** SonarQube (hoặc SonarCloud), Trivy `fs`.
4. **Build image** BE và FE, tag bằng **git SHA** (không dùng `latest`), truyền `APP_VERSION` / `GIT_COMMIT` vào build-arg của BE.
5. **Trivy quét image TRƯỚC khi push** → có lỗ hổng CRITICAL thì fail.
6. Push lên registry (Docker Hub/GHCR).
7. (Cộng điểm) Chỉ build service có file thay đổi (`be/**` hoặc `fe/**`).

**Xong khi:** mở PR thì pipeline chạy; image trên registry có tag là SHA; footer web hiện đúng SHA sau khi deploy.

---

## Giai đoạn 3 – Hạ tầng và Kubernetes (Coursera course 4, 5)

### D9. Hạ tầng (Terraform + Ansible)
- Terraform dựng VM/network; Ansible cài K3s (hoặc dùng AKS/EKS, theo hướng nhóm chốt).

### D10. Manifest K8s cho app
Gợi ý các object cần có, tự viết:
- `Namespace` cho dev/prod.
- MySQL: `StatefulSet` + `PersistentVolumeClaim` + `Secret`. Redis: `Deployment` (không cần lưu dữ liệu).
- **Migration:** `Job` chạy image `migrate/migrate` với thư mục migrations (gợi ý: đóng migrations vào image riêng, hoặc dùng `ConfigMap`). Không cho BE tự migrate.
- BE: `Deployment` 2 replica, `livenessProbe` → `/health`, `readinessProbe` → `/ready`, `resources` requests/limits, `securityContext` (`runAsNonRoot`, `readOnlyRootFilesystem`).
- FE: `Deployment` + `Service`.
- `Ingress`: `/api` → BE, `/` → FE (khi đó Nginx của FE không cần proxy `/api` nữa, nghĩ xem vì sao).
- (Cộng điểm) `HorizontalPodAutoscaler` cho BE; `NetworkPolicy` chỉ cho BE nói chuyện với MySQL/Redis.

**Xong khi:** `kubectl rollout restart deploy/be` mà web không gián đoạn (nhờ readiness + tắt êm).

### D11. GitOps (ArgoCD) và rollback
- Repo manifest riêng; CI cập nhật tag image → ArgoCD tự sync.
- Demo: deploy bản `FAIL_RATE=0.5` → alert → `git revert` → hệ thống tự hồi phục.

---

## Giai đoạn 4 – Giám sát (tự học thêm ngoài khóa)

### D12. Prometheus + Grafana
- Scrape `be:5000/metrics`. Các metric có sẵn: `http_requests_total`, `http_request_duration_seconds`, `orders_created_total`, `cache_requests_total`, `app_info`.
- Dashboard gợi ý: request/giây theo route, tỉ lệ lỗi 5xx, p95 latency, cache hit ratio, số đơn mỗi phút, version đang chạy.
- Tự viết PromQL (gợi ý: `rate(...)`, `histogram_quantile(0.95, ...)`).

### D13. Alert
- Tỉ lệ 5xx > 5% trong 5 phút; p95 > 1s; `/ready` fail.
- Thử bằng `FAIL_RATE` và `SLOW_MS`.

### D14. Log (Loki + Grafana Alloy)
- Log BE đã là JSON một dòng, có `request_id` → parse thành label/field.
- Demo: lấy `request_id` trên toast lỗi ở web → tìm ra đúng dòng log trong Grafana.

### D15. Load test (k6)
- Script k6 gọi `GET /api/products` và `POST /api/orders`; so sánh latency khi bật và khi tắt Redis.
