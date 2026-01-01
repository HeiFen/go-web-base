# -------------------------------------------------------------------
# 第一阶段：构建 (Builder)
# -------------------------------------------------------------------
FROM golang:1.25-alpine AS builder

# 设置环境变量
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOPROXY=https://goproxy.cn,direct

WORKDIR /build

# 复制依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译
COPY . .
# 编译
RUN go build -ldflags="-s -w" -o app .

# -------------------------------------------------------------------
# 第二阶段：运行 (Runner)
# -------------------------------------------------------------------
FROM alpine:latest

# 安装基础证书
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# 从 builder 复制编译好的 app
COPY --from=builder /build/app .

EXPOSE 8080

CMD ["./app"]