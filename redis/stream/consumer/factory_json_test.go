//
// FilePath    : go-utils\redis\stream\consumer\factory_json_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : Redis Stream 历史消息的 JSON 读取回归测试.
//

package consumer

import (
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// TestParseMessageValueReadsLegacyJSON 验证消费者仍能解析队列中既有格式的消息.
func TestParseMessageValueReadsLegacyJSON(t *testing.T) {
	type payload struct {
		DisplayName string   `json:"display_name"`
		Active      bool     `json:"active,string"`
		Flags       []string `json:"flags"`
		Bytes       [2]byte  `json:"bytes"`
	}

	for _, tc := range []struct {
		name  string
		value any
		want  *payload
	}{
		{
			name:  "legacy names and field formats",
			value: `{"DISPLAY_NAME":"first","DISPLAY_NAME":"last","display-name":"ignored","active":"true","flags":null,"bytes":[1,2]}`,
			want:  &payload{DisplayName: "last", Active: true, Bytes: [2]byte{1, 2}},
		},
		{name: "malformed JSON", value: `{"flags":`},
		{name: "non-string message", value: 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := redis.XMessage{Values: map[string]any{"payload": tc.value}}
			got, err := parseMessageValue[payload](message, "payload")
			if tc.want == nil {
				require.Error(t, err)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
