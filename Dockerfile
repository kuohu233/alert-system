# ---- 阶段 1：编译 ----
FROM golang:1.27-alpine AS builder
WORKDIR /src

# 先只拷贝依赖文件，依赖没变时可以命中缓存，构建更快
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

# ---- 阶段 2：运行 ----
FROM alpine:3.20
RUN adduser -D -u 10001 app
USER app
COPY --from=builder /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]