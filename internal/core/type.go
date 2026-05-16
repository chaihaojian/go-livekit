package core

// RoomInfo 是 go-livekit 对外暴露的统一直播间模型。
//
// 不同平台的原始字段差异很大：B 站有 short_id / room_id，斗鱼、虎牙也会有各自的状态码。
// 上层 CLI 只依赖这个结构体，可以把平台差异限制在 internal/platform 目录里。
type RoomInfo struct {
	Platform string   `json:"platform"`
	RoomID   string   `json:"room_id"`
	Title    string   `json:"title"`
	Anchor   string   `json:"anchor"`
	IsLive   bool     `json:"is_live"`
	Streams  []Stream `json:"streams"`
}

// Stream 表示一个可播放的直播流地址。
//
// 第一阶段只查询房间信息，所以 Streams 可能是空切片；后续接入 HLS/FLV 地址时再填充。
type Stream struct {
	Quality string `json:"quality"`
	URL     string `json:"url"`
}
