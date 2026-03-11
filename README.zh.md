[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/netipzh/release.yml?branch=main&label=BUILD)](https://github.com/yylego/netipzh/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/netipzh)](https://pkg.go.dev/github.com/yylego/netipzh)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/netipzh/main.svg)](https://coveralls.io/github/yylego/netipzh?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25+-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/netipzh.svg)](https://github.com/yylego/netipzh/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/netipzh)](https://goreportcard.com/report/github.com/yylego/netipzh)

# netipzh

使用中文函数名和增强错误处理的轻量级 Go IP 地址和网络操作包

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->
## 英文文档

[ENGLISH README](README.md)
<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

---

## 免责声明

使用中文编写 Go 代码在技术上可行，但在实际工程中极不推荐。这种做法不适用于任何正式或商业场景，采用它的团队或公司可能面临同行的轻视和行业的负面评价，在商业公司中尤其可能成为被业内议论的对象。该项目仅供学习和研究，请勿在正式工程中采用。

---

## 主要特性

🎯 **中文函数名**: 基于 Go 标准 net/netip 库的直观中文命名封装
🔒 **增强错误上下文**: 使用 `github.com/pkg/errors` 提供丰富的错误上下文和堆栈跟踪
🎨 **类型安全操作**: 返回指针类型，错误时支持 nil 值，符合 Go 惯用法
📊 **全面覆盖**: IP 地址（IPv4/IPv6）、端口和 CIDR 前缀
🌐 **清晰错误返回**: 标准错误处理和增强的上下文信息

## 安装

```bash
go get github.com/yylego/netipzh
```

## 快速开始

### IP 地址解析

使用 `P解析地址` 解析 IPv4 和 IPv6 地址。

```go
package main

import (
	"fmt"

	"github.com/yylego/netipzh"
	"github.com/yylego/rese"
)

func main() {
	// 解析 IPv4 地址
	ipv4 := rese.P1(netipzh.P解析地址("192.168.1.100"))
	fmt.Printf("IPv4 地址: %s\n", ipv4.String())
	fmt.Printf("是否 IPv4: %v\n", ipv4.Is4())
	fmt.Printf("是否私有地址: %v\n", ipv4.IsPrivate())

	fmt.Println()

	// 解析 IPv6 地址
	ipv6 := rese.P1(netipzh.P解析地址("2001:db8::1"))
	fmt.Printf("IPv6 地址: %s\n", ipv6.String())
	fmt.Printf("是否 IPv6: %v\n", ipv6.Is6())
	fmt.Printf("是否回环地址: %v\n", ipv6.IsLoopback())
}
```

⬆️ **源码:** [源码](internal/demos/demo1x/main.go)

### 地址和端口操作

使用 `P解析地址端口` 和 `G构建地址端口` 解析和构建地址:端口组合。

```go
package main

import (
	"fmt"

	"github.com/yylego/netipzh"
	"github.com/yylego/rese"
)

func main() {
	// 解析地址和端口
	addrPort := rese.P1(netipzh.P解析地址端口("192.168.1.100:8080"))
	fmt.Printf("地址:端口: %s\n", addrPort.String())
	fmt.Printf("地址: %s\n", addrPort.Addr().String())
	fmt.Printf("端口: %d\n", addrPort.Port())

	fmt.Println()

	// 构建地址和端口
	addr := rese.P1(netipzh.P解析地址("10.0.0.1"))
	newAddrPort := netipzh.G构建地址端口(*addr, 443)
	fmt.Printf("构建结果: %s\n", newAddrPort.String())
	fmt.Printf("端口: %d\n", newAddrPort.Port())
}
```

⬆️ **源码:** [源码](internal/demos/demo2x/main.go)

### 网络前缀操作

使用 `P解析前缀` 和 `G构建前缀` 解析和构建 CIDR 网络前缀。

```go
package main

import (
	"fmt"

	"github.com/yylego/netipzh"
	"github.com/yylego/rese"
)

func main() {
	// 解析 CIDR 前缀
	prefix := rese.P1(netipzh.P解析前缀("192.168.1.0/24"))
	fmt.Printf("前缀: %s\n", prefix.String())
	fmt.Printf("网络地址: %s\n", prefix.Addr().String())
	fmt.Printf("前缀位数: %d\n", prefix.Bits())
	fmt.Printf("是否有效: %v\n", prefix.IsValid())

	fmt.Println()

	// 从地址构建前缀
	addr := rese.P1(netipzh.P解析地址("10.0.0.0"))
	newPrefix := rese.P1(netipzh.G构建前缀(*addr, 16))
	fmt.Printf("构建的前缀: %s\n", newPrefix.String())
	fmt.Printf("前缀位数: %d\n", newPrefix.Bits())

	// 检查地址是否在前缀中
	testAddr := rese.P1(netipzh.P解析地址("10.0.5.100"))
	fmt.Printf("%s 是否在 %s 中? %v\n", testAddr.String(), newPrefix.String(), newPrefix.Contains(*testAddr))
}
```

⬆️ **源码:** [源码](internal/demos/demo3x/main.go)

## API 参考

### 主包函数

#### 解析函数

- `P解析地址(s string) (*netip.Addr, error)` - 将字符串解析为 IP 地址（IPv4 或 IPv6）
- `P解析地址端口(s string) (*netip.AddrPort, error)` - 将字符串解析为地址:端口组合
- `P解析前缀(s string) (*netip.Prefix, error)` - 将字符串解析为 CIDR 网络前缀

#### 构建函数

- `G构建地址端口(addr netip.Addr, port uint16) *netip.AddrPort` - 从地址和端口构建 AddrPort
- `G构建前缀(addr netip.Addr, bits int) (*netip.Prefix, error)` - 从地址和位长度构建 Prefix

## 错误上下文

该包的错误包含增强的上下文信息：

```go
addr, err := netipzh.P解析地址("invalid.ip.address")
if err != nil {
    // 错误包含上下文："解析地址错误: <原始消息>"
    // 加上 github.com/pkg/errors 的完整堆栈跟踪
    fmt.Printf("%+v\n", err) // 打印带堆栈跟踪的错误信息
}
```

## 函数名含义

- `P解析地址` - Parse Address（解析地址）
- `P解析地址端口` - Parse Address Port（解析地址端口）
- `P解析前缀` - Parse Prefix（解析前缀）
- `G构建地址端口` - Generate Address Port（构建地址端口）
- `G构建前缀` - Generate Prefix（构建前缀）

## 安全类型操作

函数返回指针类型，发生错误时支持惯用的 nil 检查：

```go
addr, err := netipzh.P解析地址("192.168.1.1")
if err != nil {
    // 处理错误
    return
}
// addr 是 *netip.Addr，此时保证非 nil
fmt.Println(addr.String())
```

## 安全性

该包使用 Go 标准库 `net/netip`，提供安全高效的 IP 地址操作。netip 包设计为零分配且可防止常见的 IP 地址解析漏洞。

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-09-26 07:39:27.188023 +0000 UTC -->

## 📄 许可证类型

MIT 许可证。详见 [LICENSE](LICENSE)。

---

## 🤝 项目贡献

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **发现问题？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **功能建议？** 创建 issue 讨论您的想法
- 📖 **文档疑惑？** 报告问题，帮助我们改进文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，帮助我们优化性能
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：为面向用户的更改更新文档，并使用有意义的提交消息
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来为此项目做出贡献。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/netipzh.svg?variant=adaptive)](https://starchart.cc/yylego/netipzh)
