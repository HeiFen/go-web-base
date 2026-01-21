# ===================================================================
# 第一阶段：构建 (Builder)
# ===================================================================
FROM golang:1.25-alpine AS builder

# 设置工作目录
WORKDIR /app

# 1. 设置环境变量
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://goproxy.cn,direct

# 2. 缓存依赖 (优化构建速度)
COPY go.mod go.sum ./
RUN go mod download

# 3. 复制代码并编译
COPY . .
# -ldflags="-s -w" 减小体积
RUN go build -ldflags="-s -w" -o main .


# ===================================================================
# 第二阶段：运行 (Runner)
# ===================================================================
FROM alpine:latest

WORKDIR /app

# 1. 换源并安装基础工具 (解决时区和 HTTPS 证书问题)
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache ca-certificates tzdata

# 2. 设置时区为上海 (非常重要，否则日志时间不对)
ENV TZ=Asia/Shanghai

# 3. 复制二进制文件
COPY --from=builder /app/main .

# 4. ⚠️ 关键：复制默认配置文件
COPY config.yaml .

# 暴露端口
EXPOSE 8080

CMD ["./main"]