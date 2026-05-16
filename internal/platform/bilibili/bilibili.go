package bilibili

import (
	"context"

	"github.com/chaihaojian/go-livekit/internal/core"
)

type Client struct{}

func New() *Client {
	return &Client{}
}

func (c *Client) GetRoomInfo(ctx context.Context, roomID string) (*core.RoomInfo, error) {
	_ = ctx

	return &core.RoomInfo{
		Platform: "bilibili",
		RoomID:   roomID,
		Title:    "mock bilibili live room",
		Anchor:   "mock anchor",
		IsLive:   false,
		Streams:  []core.Stream{},
	}, nil
}
