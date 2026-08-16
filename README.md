# cpuinfo

想知道机器几个核、啥架构，`nproc` 在 Windows 没有。cpuinfo 用 Go 的 `runtime` 直接拿：

```bash
cpuinfo
```

输出系统/架构、逻辑核数、GOMAXPROCS。Linux 上还会从 `/proc/cpuinfo` 抠出 CPU 型号。纯标准库，跨平台。

## License

MIT
