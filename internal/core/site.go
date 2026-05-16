package core

import "context"

type Site interface {
	//这里为什么要加一个ctx？
	GetRoomInfo(ctx context.Context, roomID string) (*RoomInfo, error)
}
