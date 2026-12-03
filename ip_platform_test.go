//
// FilePath    : go-utils\ip_platform_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : IP 归属地响应的 JSON 格式回归测试.
//

package utils

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type ipLocationTestTransport func(*http.Request) (*http.Response, error)

// RoundTrip 将 IP API 请求交给测试定义的响应处理函数.
func (f ipLocationTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// TestGetIPLocationJSONResponse 验证第三方响应的字段名匹配和错误处理.
func TestGetIPLocationJSONResponse(t *testing.T) {
	originalClient := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = originalClient })

	for _, tc := range []struct {
		name string
		body string
		want *Location
	}{
		{
			name: "case insensitive fields",
			body: `{"status":"success","COUNTRY":"中国","regionname":"江苏","city":"南京","query":"192.0.2.1"}`,
			want: &Location{Status: "success", Country: "中国", RegionName: "江苏", City: "南京"},
		},
		{
			name: "malformed body",
			body: `{"status":"success"} trailing`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http.DefaultClient = &http.Client{
				Transport: ipLocationTestTransport(func(r *http.Request) (*http.Response, error) {
					require.Equal(t, "http://ip-api.com/json/192.0.2.1?lang=zh-CN", r.URL.String())
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(tc.body)),
					}, nil
				}),
			}

			got, err := GetIPLocation("192.0.2.1")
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
