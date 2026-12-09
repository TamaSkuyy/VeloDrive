# Production multi-stage build for VeloDrive (Laravel for Go + Inertia/React).

FROM node:24-alpine AS frontend

WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci

COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build


FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app .


FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata curl \
    && addgroup -S appgroup \
    && adduser -S -G appgroup appuser

WORKDIR /app

COPY --from=builder /out/app /app/app
COPY --from=frontend /src/public /app/public

RUN mkdir -p \
        storage/app/private \
        storage/app/public \
        storage/framework/sessions \
        storage/logs \
    && chown -R appuser:appgroup /app

USER appuser

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8000/up || exit 1

ENTRYPOINT ["./app"]
