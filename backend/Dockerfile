# ---- build stage ----
FROM golang:1.25-alpine AS build
WORKDIR /src

# Cache deps
COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/node-agent ./cmd/node-agent

# ---- runtime stage ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
USER app
WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /out/node-agent /app/node-agent
EXPOSE 8080
ENTRYPOINT ["/app/api"]
