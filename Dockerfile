FROM golang:1.27.1-alpine AS builder

WORKDIR /app

# 国内服务器构建慢的话可取消下面两行注释，换国内代理
ENV GOPROXY=https://goproxy.cn,direct
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main .

FROM alpine:latest

WORKDIR /app
# 装时区数据，避免 time.Now / loc=Local 时区异常
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]