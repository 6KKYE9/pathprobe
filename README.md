# pathprobe

一批服务健康不健康，一个个 curl 太慢。pathprobe 并发探测多个 URL，给每个打出延迟和状态码：

```bash
pathprobe http://a.com http://b.com:8080/health
```

每个请求独立超时（默认 5 秒），互不阻塞。只要有一个连不上就以非零退出，方便接进监控脚本。纯标准库 `net/http`。

## License

MIT
