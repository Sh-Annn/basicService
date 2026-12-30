# Build
FROM golang:1.27.5-alpine AS builder
WORKDIR /app

ENV GOPROXY=https://goproxy.cn|https://goproxy.io
ENV GOSUMDB=sum.golang.google.cn


COPY go.mod go.sum ./
RUN go mod download -x

COPY . .
RUN go build -o app .

# Run
FROM scratch

WORKDIR /app

COPY --from=builder /app/app .

EXPOSE 8080

ENTRYPOINT ["./app"]
