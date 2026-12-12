FROM node:22-bookworm-slim AS console
WORKDIR /web
COPY frontend/package*.json ./
RUN npm ci --no-fund --no-audit
COPY frontend/ ./
RUN npm run build

FROM golang:1.24-bookworm AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY database/ database/
COPY internal/ internal/
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/simulator ./cmd/simulator && \
    for name in api control-api gateway worker; do CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "/out/$name" "./cmd/$name" || exit 1; done

FROM debian:bookworm-slim
WORKDIR /app
RUN mkdir /data && chown 10001:10001 /data
COPY --from=go-build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-build /out/ /app/
COPY --from=console /web/dist /app/frontend/dist
USER 10001:10001
EXPOSE 8080
CMD ["/app/api"]
