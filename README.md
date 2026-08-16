# relayhub

本地起了一堆服务（API、前端、静态站），端口七零八落，还想统一看流量。relayhub 是个轻量反向代理：一个入口把请求按路径转发到不同上游，顺手把每个上游的请求数、上下行字节、错误数都记下来，打开 `/__stats` 就能看。

## 起

```bash
relayhub -addr :8080 -api http://127.0.0.1:9000
```

所有打到 `:8080` 的请求都转发到 `-api` 指的上游。

## 看统计

```bash
curl localhost:8080/__stats
```

返回：

```json
{ "backends": [ { "name": "api", "requests": 12, "bytesIn": 0, "bytesOut": 3456, "errors": 0 } ] }
```

## 多上游

在代码里加 `Backend` 就行，按 `PathPrefix` 长短自动优先匹配更具体的路径：

```go
backends := []proxy.Backend{
    {Name: "api",  Upstream: "http://127.0.0.1:9000", PathPrefix: "/api/"},
    {Name: "web",  Upstream: "http://127.0.0.1:9100", PathPrefix: "/"},
}
```

## 几个实现上的坑

- 统计下行字节靠在 `ModifyResponse` 里读一次响应体再放回。普通响应没负担，但**超大流式响应（比如一直吐的 SSE）不适合这套计数**，会先把 body 全读进内存。
- 上游连不上时返回 502 并把这次记成错误，不会把连接失败吞掉。
- 转发时会重写 `Host` 为上游的 host，多数后端能正常识别。

## License

MIT
