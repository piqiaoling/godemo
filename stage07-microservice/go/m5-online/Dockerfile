# docker build -f stage07-microservice/go/m5-online/Dockerfile -t godemo-m5 .
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/m5 ./stage07-microservice/go/m5-online

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=builder /out/m5 /usr/local/bin/m5
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/m5"]
