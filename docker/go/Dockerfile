FROM golang:1.27-alpine AS base

WORKDIR /app

COPY ./src/go.mod ./src/go.sum ./
RUN go mod download

FROM base AS dev
# Устанавливаем утилиту для live-reload 
RUN go install github.com/air-verse/air@latest
COPY src/ ./
COPY ./.air.toml ./
CMD ["air", "-c", ".air.toml"]


FROM base AS builder
COPY src/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -trimpath -o /app/bin/server ./cmd/server


FROM gcr.io/distroless/static-debian12 AS prod
COPY --from=builder /app/bin/server /server
USER nonroot:nonroot
ENTRYPOINT ["/server"]

