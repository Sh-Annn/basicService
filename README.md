这是一个框架练习项目，使用一些常用的框架来实现简单的服务。

- gin: HTTP API
- swagger: API 文档
- postgresql: 数据库
- gorm: 数据库模型操作
- docker file: 构建 docker 镜像



运行:
```
cd docker && docker compose up
```

运行后的swagger文档路径: http://localhost:8080/swagger/index.html

HTTP API(http://localhost:8080):
- /api/v1/ping 返回pong
- /api/v1/user/:id 查询数据库返回指定用户信息
- /api/v1/user/register 注册用户
