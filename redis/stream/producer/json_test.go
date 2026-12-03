//
// FilePath    : go-utils\redis\stream\producer\json_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : Redis Stream 消息的 JSON 写入格式回归测试.
//

package producer

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// TestAddMessageToStreamJSON 验证写入 Redis Stream 的消息格式可供旧消费者读取.
func TestAddMessageToStreamJSON(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { require.NoError(t, client.Close()) })

	producer := BaseProducer[map[string]any]{
		StreamName: "stream:test",
		MsgKey:     "payload",
		Ctx:        t.Context(),
		Rdb:        client,
	}

	info, err := producer.AddMessageToStream(map[string]any{
		"z": []string(nil),
		"a": "<消息>",
	})
	require.NoError(t, err)

	messages, err := client.XRange(t.Context(), "stream:test", "-", "+").Result()
	require.NoError(t, err)
	require.Len(t, messages, 1)
	require.Equal(t, messages[0].ID, info.ID)
	require.Equal(t, `{"a":"\u003c消息\u003e","z":null}`, messages[0].Values["payload"])

	_, err = producer.AddMessageToStream(map[string]any{"unsupported": make(chan int)})
	require.Error(t, err)
	count, err := client.XLen(t.Context(), "stream:test").Result()
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
}
