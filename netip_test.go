package netipzh

import (
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestP解析地址(t *testing.T) {
	t.Run("IPv4Address", func(t *testing.T) {
		addr, err := P解析地址("192.168.1.1")
		require.NoError(t, err, "P解析地址 should not return error")
		require.NotNil(t, addr, "addr should not be nil")
		require.True(t, addr.Is4(), "Should be IPv4 address")
		require.Equal(t, "192.168.1.1", addr.String())
	})

	t.Run("IPv6Address", func(t *testing.T) {
		addr, err := P解析地址("::1")
		require.NoError(t, err, "P解析地址 should not return error")
		require.NotNil(t, addr, "addr should not be nil")
		require.True(t, addr.Is6(), "Should be IPv6 address")
		require.Equal(t, "::1", addr.String())
	})

	t.Run("InvalidAddress", func(t *testing.T) {
		addr, err := P解析地址("invalid.ip.address")
		require.Error(t, err, "P解析地址 should return error for invalid input")
		require.Nil(t, addr, "addr should be nil on error")
	})

	t.Run("EmptyString", func(t *testing.T) {
		addr, err := P解析地址("")
		require.Error(t, err, "P解析地址 should return error for empty string")
		require.Nil(t, addr, "addr should be nil on error")
	})
}

func TestP解析地址端口(t *testing.T) {
	t.Run("IPv4WithPort", func(t *testing.T) {
		addrPort, err := P解析地址端口("192.168.1.1:8080")
		require.NoError(t, err, "P解析地址端口 should not return error")
		require.NotNil(t, addrPort, "addrPort should not be nil")
		require.Equal(t, "192.168.1.1", addrPort.Addr().String())
		require.Equal(t, uint16(8080), addrPort.Port())
	})

	t.Run("IPv6WithPort", func(t *testing.T) {
		addrPort, err := P解析地址端口("[::1]:8080")
		require.NoError(t, err, "P解析地址端口 should not return error")
		require.NotNil(t, addrPort, "addrPort should not be nil")
		require.Equal(t, "::1", addrPort.Addr().String())
		require.Equal(t, uint16(8080), addrPort.Port())
	})

	t.Run("InvalidFormat", func(t *testing.T) {
		addrPort, err := P解析地址端口("192.168.1.1")
		require.Error(t, err, "P解析地址端口 should return error for missing port")
		require.Nil(t, addrPort, "addrPort should be nil on error")
	})

	t.Run("InvalidPort", func(t *testing.T) {
		addrPort, err := P解析地址端口("192.168.1.1:999999")
		require.Error(t, err, "P解析地址端口 should return error for invalid port")
		require.Nil(t, addrPort, "addrPort should be nil on error")
	})
}

func TestP解析前缀(t *testing.T) {
	t.Run("IPv4CIDR", func(t *testing.T) {
		prefix, err := P解析前缀("192.168.1.0/24")
		require.NoError(t, err, "P解析前缀 should not return error")
		require.NotNil(t, prefix, "prefix should not be nil")
		require.Equal(t, "192.168.1.0/24", prefix.String())
		require.True(t, prefix.Addr().Is4(), "Should be IPv4 prefix")
	})

	t.Run("IPv6CIDR", func(t *testing.T) {
		prefix, err := P解析前缀("2001:db8::/32")
		require.NoError(t, err, "P解析前缀 should not return error")
		require.NotNil(t, prefix, "prefix should not be nil")
		require.Equal(t, "2001:db8::/32", prefix.String())
		require.True(t, prefix.Addr().Is6(), "Should be IPv6 prefix")
	})

	t.Run("InvalidCIDR", func(t *testing.T) {
		prefix, err := P解析前缀("192.168.1.0")
		require.Error(t, err, "P解析前缀 should return error for missing prefix length")
		require.Nil(t, prefix, "prefix should be nil on error")
	})

	t.Run("InvalidPrefixLength", func(t *testing.T) {
		prefix, err := P解析前缀("192.168.1.0/99")
		require.Error(t, err, "P解析前缀 should return error for invalid prefix length")
		require.Nil(t, prefix, "prefix should be nil on error")
	})
}

func TestG构建地址端口(t *testing.T) {
	t.Run("ConstructIPv4WithPort", func(t *testing.T) {
		addr := netip.MustParseAddr("192.168.1.1")
		addrPort := G构建地址端口(addr, 8080)
		require.NotNil(t, addrPort, "addrPort should not be nil")
		require.Equal(t, "192.168.1.1:8080", addrPort.String())
		require.Equal(t, uint16(8080), addrPort.Port())
	})

	t.Run("ConstructIPv6WithPort", func(t *testing.T) {
		addr := netip.MustParseAddr("::1")
		addrPort := G构建地址端口(addr, 443)
		require.NotNil(t, addrPort, "addrPort should not be nil")
		require.Equal(t, "[::1]:443", addrPort.String())
		require.Equal(t, uint16(443), addrPort.Port())
	})

	t.Run("PortZero", func(t *testing.T) {
		addr := netip.MustParseAddr("127.0.0.1")
		addrPort := G构建地址端口(addr, 0)
		require.NotNil(t, addrPort, "addrPort should not be nil")
		require.Equal(t, uint16(0), addrPort.Port())
	})
}

func TestG构建前缀(t *testing.T) {
	t.Run("ConstructIPv4Prefix", func(t *testing.T) {
		addr := netip.MustParseAddr("192.168.1.0")
		prefix, err := G构建前缀(addr, 24)
		require.NoError(t, err, "G构建前缀 should not return error")
		require.NotNil(t, prefix, "prefix should not be nil")
		require.Equal(t, "192.168.1.0/24", prefix.String())
	})

	t.Run("ConstructIPv6Prefix", func(t *testing.T) {
		addr := netip.MustParseAddr("2001:db8::")
		prefix, err := G构建前缀(addr, 32)
		require.NoError(t, err, "G构建前缀 should not return error")
		require.NotNil(t, prefix, "prefix should not be nil")
		require.Equal(t, "2001:db8::/32", prefix.String())
	})

	t.Run("InvalidBitsForIPv4", func(t *testing.T) {
		addr := netip.MustParseAddr("192.168.1.0")
		prefix, err := G构建前缀(addr, 33)
		require.Error(t, err, "G构建前缀 should return error for bits > 32 on IPv4")
		require.Nil(t, prefix, "prefix should be nil on error")
	})

	t.Run("InvalidBitsForIPv6", func(t *testing.T) {
		addr := netip.MustParseAddr("::1")
		prefix, err := G构建前缀(addr, 129)
		require.Error(t, err, "G构建前缀 should return error for bits > 128 on IPv6")
		require.Nil(t, prefix, "prefix should be nil on error")
	})

	t.Run("NegativeBits", func(t *testing.T) {
		addr := netip.MustParseAddr("192.168.1.0")
		prefix, err := G构建前缀(addr, -1)
		require.Error(t, err, "G构建前缀 should return error for negative bits")
		require.Nil(t, prefix, "prefix should be nil on error")
	})
}
