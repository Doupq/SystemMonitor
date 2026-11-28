package model

// NetworkInfo 表示一个网络接口的流量和状态信息。
type NetworkInfo struct {
	// InterfaceName 网络接口名称，例如 Ethernet、Wi-Fi、eth0。
	InterfaceName string `json:"interfaceName"`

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
