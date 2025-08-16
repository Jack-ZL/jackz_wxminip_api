# 指定go的版本
FROM golang:1.22
LABEL authors="zlitm"
# 工作目录
WORKDIR /www/wwwroot/jackz_wxminip_api
# 将文件复制到镜像
ADD . /www/wwwroot/jackz_wxminip_api
# go 环境设置
RUN go env -w GO111MODULE=on
RUN go env -w GOPROXY=https://goproxy.cn,direct
# 获取项目的所有依赖包
RUN go get ./...
# 执行操作
RUN go build main.go
# 监听端口
EXPOSE 8082
# 程序入口
ENTRYPOINT ["./main"]