# 多阶段构建 Dockerfile

# 阶段 1: 构建阶段
FROM golang:1.24.6-alpine AS builder

WORKDIR /build

# 复制 go mod 文件并下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建主程序
RUN CGO_ENABLED=0 GOOS=linux go build -o main cmd/server/main.go

# 阶段 2: 运行阶段
FROM alpine:latest

WORKDIR /app

# 安装时区数据
RUN apk add --no-cache tzdata

# 从构建阶段复制二进制文件
COPY --from=builder /build/main .

# 复制配置文件
COPY --from=builder /build/configs ./configs
# 将 config.example.yaml 重命名为 config.yaml
RUN if [ -f ./configs/config.example.yaml ]; then \
      mv ./configs/config.example.yaml ./configs/config.yaml; \
    fi

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./main"]
