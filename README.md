# go-book-api

## 项目说明

`go-book-api` 是一个使用内存存储的图书管理 REST API。它提供图书的创建、查询、更新、删除，以及借阅和归还记录管理；启动后默认监听 `:8080`。

主要接口：

- `GET /health`
- `GET /books`、`POST /books`
- `GET /books/{id}`、`PUT /books/{id}`、`DELETE /books/{id}`
- `POST /books/{id}/borrow`
- `GET /loans`
- `POST /loans/{id}/return`

## 标准命令

```bash
go build ./...     # 编译
go test ./...      # 测试
go run ./cmd       # 启动
```

可通过 `ADDR` 环境变量调整监听地址，例如：

```bash
ADDR=:9090 go run ./cmd
```

## Docker 命令

```bash
docker build -t <image_name> .                      # 构建镜像
docker run -it <image_name>:latest                  # 运行容器
docker build --platform linux/arm64 -t <image_name> .  # 构建 arm64
```

也可以使用脚本：

```bash
./benzhi.build_docker.sh go-book-api linux/amd64
```