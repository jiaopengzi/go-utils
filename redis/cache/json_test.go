//
// FilePath    : go-utils\redis\cache\json_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : Redis 缓存 JSON 数据的读写和比较回归测试.
//

package cache

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestStructCachePreservesStoredJSON 验证缓存依照既有 JSON 格式写入并逐字节比较历史数据.
func TestStructCachePreservesStoredJSON(t *testing.T) {
	client, server, cleanup := newCacheClientForTest(t)
	defer cleanup()

	ctx := t.Context()
	value := map[string]any{
		"z": []string(nil),
		"b": map[string]string(nil),
		"a": "<&>\u2028\u2029",
		"i": [2]byte{1, 2},
		"m": struct {
			Enabled bool `json:"enabled,omitempty"`
			Count   int  `json:"count,omitempty"`
		}{},
	}
	const want = `{"a":"\u003c\u0026\u003e\u2028\u2029","b":null,"i":[1,2],"m":{},"z":null}`

	require.NoError(t, server.Set("cache:legacy", want))
	matches, err := client.CheckWithStruct(ctx, "cache:legacy", value)
	require.NoError(t, err)
	require.True(t, matches)

	require.NoError(t, client.SetStringWithStruct(ctx, "cache:new", value, 0))
	got, err := server.Get("cache:new")
	require.NoError(t, err)
	require.Equal(t, want, got)

	matches, err = client.CheckWithStruct(ctx, "cache:new", map[string]any{"a": "different"})
	require.NoError(t, err)
	require.False(t, matches)
}

// TestGetStringWithStructReadsLegacyJSON 验证读取旧缓存时保留字段名、重复成员和 null 的既有解释.
func TestGetStringWithStructReadsLegacyJSON(t *testing.T) {
	client, server, cleanup := newCacheClientForTest(t)
	defer cleanup()

	value := struct {
		Data      []string `json:"data"`
		Name      string   `json:"name"`
		Attempts  int      `json:"attempts"`
		FirstName string   `json:"first_name"`
	}{
		Data:      []string{"before"},
		Attempts:  3,
		FirstName: "preserved",
	}

	require.NoError(t, server.Set("cache:legacy", `{"DATA":null,"NAME":"first","NAME":"last","attempts":null,"first-name":"ignored"}`))
	require.NoError(t, client.GetStringWithStruct(t.Context(), "cache:legacy", &value))
	require.Nil(t, value.Data)
	require.Equal(t, "last", value.Name)
	require.Equal(t, 3, value.Attempts)
	require.Equal(t, "preserved", value.FirstName)

	require.NoError(t, server.Set("cache:malformed", `{"name":`))
	require.Error(t, client.GetStringWithStruct(t.Context(), "cache:malformed", &value))
}
