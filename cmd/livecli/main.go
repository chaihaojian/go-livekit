package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/chaihaojian/go-livekit/internal/core"
	"github.com/chaihaojian/go-livekit/internal/platform/bilibili"
)

func main() {

	if err := run(); err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: livecli <platform> <room_id>")
	}
	platform := os.Args[1]
	roomID := os.Args[2]

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	site, err := newSite(platform)
	if err != nil {
		return fmt.Errorf("new site failed: %w", err)
	}

	info, err := site.GetRoomInfo(ctx, roomID)
	if err != nil {
		return fmt.Errorf("get room info failed: %w", err)
	}

	data, err := json.MarshalIndent(info, "", " ")
	if err != nil {
		return fmt.Errorf("json marshal failed: %w", err)
	}

	fmt.Println(string(data))

	return nil
}

func newSite(platform string) (core.Site, error) {
	switch platform {
	case "bilibili":
		return bilibili.New(), nil

	default:
		return nil, fmt.Errorf("unsupported platform: %s", platform)
	}
}
