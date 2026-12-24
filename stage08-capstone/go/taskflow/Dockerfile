# docker build -f stage08-capstone/go/taskflow/Dockerfile -t taskflow-go .
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/taskflow ./stage08-capstone/go/taskflow/cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
WORKDIR /app
COPY --from=builder /out/taskflow /usr/local/bin/taskflow
COPY --from=builder /src/stage08-capstone/go/taskflow/migrations /app/migrations
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/taskflow"]
