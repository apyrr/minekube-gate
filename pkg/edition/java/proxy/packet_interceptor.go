package proxy

import "go.minekube.com/gate/pkg/gate/proto"

type ServerPacketInterceptor func(
	conn ServerConnection,
	pc *proto.PacketContext,
) (forward bool, modified *proto.PacketContext)

type ProxyPacketInterceptor func(
	player Player,
	pc *proto.PacketContext,
) (forward bool, modified *proto.PacketContext)

var serverPacketInterceptors []ServerPacketInterceptor
var proxyPacketInterceptors []ProxyPacketInterceptor

func RegisterServerPacketInterceptor(interceptor ServerPacketInterceptor) {
	serverPacketInterceptors = append(serverPacketInterceptors, interceptor)
}

func RegisterProxyPacketInterceptor(interceptor ProxyPacketInterceptor) {
	proxyPacketInterceptors = append(proxyPacketInterceptors, interceptor)
}

func ClearServerPacketInterceptors() {
	serverPacketInterceptors = nil
}

func ClearProxyPacketInterceptors() {
	serverPacketInterceptors = nil
}

func applyServerInterceptors(
	conn ServerConnection,
	pc *proto.PacketContext,
) (forward bool, result *proto.PacketContext) {
	result = pc
	for _, interceptor := range serverPacketInterceptors {
		forward, modified := interceptor(conn, result)
		if !forward {
			return false, nil
		}
		if modified != nil {
			result = modified
		}
	}
	return true, result
}

func applyProxyInterceptors(
	player Player,
	pc *proto.PacketContext,
) (forward bool, result *proto.PacketContext) {
	result = pc
	for _, interceptor := range proxyPacketInterceptors {
		forward, modified := interceptor(player, result)
		if !forward {
			return false, nil
		}
		if modified != nil {
			result = modified
		}
	}
	return true, result
}
