//
// FilePath    : go-utils\req\json_compat_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 加密 JSON 明文和解密请求体的回归测试.
//

package req

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jiaopengzi/cert/core"
	"github.com/stretchr/testify/require"
)

// TestEncryptJSONPreservesPlaintextFormat 验证加密前的明文仍使用既有的 JSON 编码.
func TestEncryptJSONPreservesPlaintextFormat(t *testing.T) {
	cert, key := generateTestCertECDSA(t)
	ciphertext, _, err := EncryptJSON(map[string]any{
		"z": []string(nil),
		"a": "<html>\u2028",
		"n": struct {
			Enabled bool `json:"enabled,omitempty"`
		}{},
	}, cert)
	require.NoError(t, err)

	bytes, err := base64.StdEncoding.DecodeString(ciphertext)
	require.NoError(t, err)
	plaintext, err := core.DecryptWithKey(key, bytes)
	require.NoError(t, err)
	require.Equal(t, `{"a":"\u003chtml\u003e\u2028","n":{},"z":null}`, string(plaintext))
}

// TestDecryptJSONReadsLegacyPlaintext 验证解密外部生成的既有 JSON 并保留目标已有字段.
func TestDecryptJSONReadsLegacyPlaintext(t *testing.T) {
	cert, key := generateTestCertECDSA(t)
	ciphertext, _, err := core.EncryptWithCert(cert, []byte(`{"NAME":"first","NAME":"last","count":null,"active":"true"}`))
	require.NoError(t, err)

	value := struct {
		Name   string `json:"name"`
		Count  int    `json:"count"`
		Active bool   `json:"active,string"`
	}{Count: 7}
	require.NoError(t, DecryptJSON(base64.StdEncoding.EncodeToString(ciphertext), key, &value))
	require.Equal(t, "last", value.Name)
	require.Equal(t, 7, value.Count)
	require.True(t, value.Active)
}

// TestDecryptAndSetBodyPreservesJSONFormat 验证解密后传给后续绑定的请求体保留既有表示.
func TestDecryptAndSetBodyPreservesJSONFormat(t *testing.T) {
	type payload struct {
		Name  string   `json:"name"`
		Items []string `json:"items"`
		Count int      `json:"count,omitempty"`
	}

	cert, key := generateTestCertECDSA(t)
	ciphertext, _, err := core.EncryptWithCert(cert, []byte(`{"NAME":"<姓名>","items":null,"count":0}`))
	require.NoError(t, err)

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	opts := &SignOptions{EncryptedData: base64.StdEncoding.EncodeToString(ciphertext), CertKey: key}

	require.NoError(t, DecryptAndSetBody[payload](c, opts))
	got, err := io.ReadAll(c.Request.Body)
	require.NoError(t, err)
	require.Equal(t, `{"name":"\u003c姓名\u003e","items":null}`, string(got))
}

// TestDecryptJSONPreservesErrorTypes 验证调用方可区分 JSON 字段类型错误和语法错误.
func TestDecryptJSONPreservesErrorTypes(t *testing.T) {
	cert, key := generateTestCertECDSA(t)
	for _, tc := range []struct {
		name      string
		plaintext string
		target    any
	}{
		{"type mismatch", `{"count":"seven"}`, new(*json.UnmarshalTypeError)},
		{"malformed input", `{"count":`, new(*json.SyntaxError)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ciphertext, _, err := core.EncryptWithCert(cert, []byte(tc.plaintext))
			require.NoError(t, err)

			var value struct {
				Count int `json:"count"`
			}
			err = DecryptJSON(base64.StdEncoding.EncodeToString(ciphertext), key, &value)
			require.ErrorAs(t, err, tc.target)
		})
	}
}
