# syntax=docker/dockerfile:1

# ---------- build ----------
FROM golang:1.26-alpine AS build
WORKDIR /src

# Cache dependency layer riêng: chỉ tải lại khi go.mod/go.sum đổi
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG APP_VERSION=dev
ARG GIT_COMMIT=unknown
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags="-s -w -X main.version=${APP_VERSION} -X main.commit=${GIT_COMMIT}" \
      -o /out/server ./cmd/server

# ---------- runtime ----------
# distroless/static: không shell, không package manager, chạy user nonroot (65532)
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
USER nonroot:nonroot
EXPOSE 5000
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/server", "healthcheck"]
ENTRYPOINT ["/server"]
