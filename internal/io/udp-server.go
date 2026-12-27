package io

import (
	"net"
)

func SetupUdpServer(serveraddress string) (*net.UDPConn, error) {
	addr, err := net.ResolveUDPAddr("udp", serveraddress)
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}
