FROM alpine:latest

WORKDIR /app

# 时区和 HTTPS 证书
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

# 复制本地交叉编译出来的 Linux 二进制
COPY main .
RUN chmod +x ./main

EXPOSE 8080

CMD ["./main"]