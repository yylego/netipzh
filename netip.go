// Package netipzh provides IP address and port operations with Chinese function names.
// Wraps Go's standard net/netip package, adding enhanced context on exceptions.
// Features type-safe operations when parsing and constructing IP addresses, ports, and network prefixes.
//
// netipzh 提供使用中文函数名的 IP 地址和端口操作功能。
// 封装 Go 标准 net/netip 包，增强异常时的上下文信息。
// 支持类型安全的 IP 地址、端口和网络前缀的解析和构建操作。
package netipzh

import (
	"net/netip"

	"github.com/pkg/errors"
)

// P解析地址 parses a string into an IP address (IPv4 and IPv6).
// s: IP address string like "192.168.1.1" and "::1"
// Returns Addr with stack trace when parsing fails
//
// P解析地址 将字符串解析为 IP 地址（IPv4 或 IPv6）
// s: IP 地址字符串，如 "192.168.1.1" 或 "::1"
// 返回 Addr 指针，解析失败时返回带堆栈跟踪的错误
func P解析地址(s string) (*netip.Addr, error) {
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return nil, errors.WithMessage(err, "解析地址错误")
	}
	return &addr, nil
}

// P解析地址端口 parses a string into an IP address with port combination.
// s: address:port string like "192.168.1.1:8080" and "[::1]:8080"
// Returns AddrPort with stack trace when parsing fails
//
// P解析地址端口 将字符串解析为 IP 地址和端口组合
// s: 地址:端口字符串，如 "192.168.1.1:8080" 或 "[::1]:8080"
// 返回 AddrPort 指针，解析失败时返回带堆栈跟踪的错误
func P解析地址端口(s string) (*netip.AddrPort, error) {
	addrPort, err := netip.ParseAddrPort(s)
	if err != nil {
		return nil, errors.WithMessage(err, "解析地址端口错误")
	}
	return &addrPort, nil
}

// P解析前缀 parses a string into an IP network prefix in CIDR notation.
// s: CIDR string like "192.168.1.0/24" and "2001:db8::/32"
// Returns Prefix with stack trace when parsing fails
//
// P解析前缀 将字符串解析为 CIDR 表示法的 IP 网络前缀
// s: CIDR 字符串，如 "192.168.1.0/24" 或 "2001:db8::/32"
// 返回 Prefix 指针，解析失败时返回带堆栈跟踪的错误
func P解析前缀(s string) (*netip.Prefix, error) {
	prefix, err := netip.ParsePrefix(s)
	if err != nil {
		return nil, errors.WithMessage(err, "解析前缀错误")
	}
	return &prefix, nil
}

// G构建地址端口 constructs an AddrPort from an IP address with a specific port
// addr: IP address (IPv4 and IPv6)
// port: specific port (0-65535)
// Returns AddrPort combining the address with the port
//
// G构建地址端口 从 IP 地址和端口号构建 AddrPort
// addr: IP 地址（IPv4 或 IPv6）
// port: 端口号（0-65535）
// 返回组合地址和端口的 AddrPort 指针
func G构建地址端口(addr netip.Addr, port uint16) *netip.AddrPort {
	addrPort := netip.AddrPortFrom(addr, port)
	return &addrPort
}

// G构建前缀 constructs a Prefix from an IP address with a specific bit length.
// addr: IP address (IPv4 and IPv6)
// bits: prefix length (0-32 when IPv4, 0-128 when IPv6)
// Returns Prefix with stack trace when bits is out of range
//
// G构建前缀 从 IP 地址和位长度构建 Prefix
// addr: IP 地址（IPv4 或 IPv6）
// bits: 前缀长度（IPv4 为 0-32，IPv6 为 0-128）
// 返回 Prefix 指针，bits 超出范围时返回带堆栈跟踪的错误
func G构建前缀(addr netip.Addr, bits int) (*netip.Prefix, error) {
	prefix, err := addr.Prefix(bits)
	if err != nil {
		return nil, errors.WithMessage(err, "构建前缀错误")
	}
	return &prefix, nil
}
