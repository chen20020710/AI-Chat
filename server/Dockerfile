FROM golang:1.25-alpine AS build

WORKDIR /src
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/server /app/server
COPY config/config.yaml /app/config/config.yaml
ENV CONFIG_PATH=/app/config/config.yaml
USER app
EXPOSE 8080
ENTRYPOINT ["/app/server"]
