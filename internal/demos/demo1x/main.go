package main

import (
	"fmt"

	"github.com/yylego/netipzh"
	"github.com/yylego/rese"
)

func main() {
	// Parse IPv4 address
	ipv4 := rese.P1(netipzh.P解析地址("192.168.1.100"))
	fmt.Printf("IPv4 Address: %s\n", ipv4.String())
	fmt.Printf("Is IPv4: %v\n", ipv4.Is4())
	fmt.Printf("Is Private: %v\n", ipv4.IsPrivate())

	fmt.Println()

	// Parse IPv6 address
	ipv6 := rese.P1(netipzh.P解析地址("2001:db8::1"))
	fmt.Printf("IPv6 Address: %s\n", ipv6.String())
	fmt.Printf("Is IPv6: %v\n", ipv6.Is6())
	fmt.Printf("Is Loopback: %v\n", ipv6.IsLoopback())
}
