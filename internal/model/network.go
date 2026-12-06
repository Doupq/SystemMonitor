package model

// NetworkInfo 表示一个网络接口的流量和状态信息。
type NetworkInfo struct {
	// InterfaceName 网络接口名称，例如 Ethernet、Wi-Fi、eth0。
	InterfaceName string `json:"interfaceName"`

	// InterfaceIndex 网络接口索引。
	InterfaceIndex int `json:"interfaceIndex"`

	// HardwareAddr 网络接口的 MAC 地址。
	HardwareAddr string `json:"hardwareAddr"`

	// MTU 网络接口的最大传输单元，单位：字节。
	MTU int `json:"mtu"`

	// Flags 网络接口标志，例如 up、broadcast、loopback。
	Flags []string `json:"flags"`

	// BytesSent 累计发送流量，单位：字节。
	BytesSent uint64 `json:"bytesSent"`

	// BytesRecv 累计接收流量，单位：字节。
	BytesRecv uint64 `json:"bytesRecv"`

	// PacketsSent 累计发送数据包数量。
	PacketsSent uint64 `json:"packetsSent"`

	// PacketsRecv 累计接收数据包数量。
	PacketsRecv uint64 `json:"packetsRecv"`

	// ErrorsIn 接收错误的数据包数量。
	ErrorsIn uint64 `json:"errorsIn"`

	// ErrorsOut 发送错误的数据包数量。
	ErrorsOut uint64 `json:"errorsOut"`

	// SendRate 当前发送速度，单位：字节/秒。
	SendRate float64 `json:"sendRate"`

	// ReceiveRate 当前接收速度，单位：字节/秒。
	ReceiveRate float64 `json:"receiveRate"`

	// IsUp 网络接口是否处于启用状态。
	IsUp bool `json:"isUp"`
}
