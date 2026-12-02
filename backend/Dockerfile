# Builds all WebhookBox Go services into one small image.
# Pick the service with the container command: /app/api, /app/ingest, /app/worker or /app/migrate.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/ /app/
USER nonroot:nonroot
ENTRYPOINT []
CMD ["/app/api"]
