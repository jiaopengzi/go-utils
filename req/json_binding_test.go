//
// FilePath    : go-utils\req\json_binding_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 验证 Gin 绑定和解密请求中的 JSON v2 错误类型。
//

package req

import (
	"encoding/json/jsontext"
	jsonV2 "encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/jiaopengzi/go-utils/types"
	"github.com/stretchr/testify/require"
)

func TestGinJSONBinding(t *testing.T) {
	type input struct {
		ID types.JSONUint64 `json:"id" binding:"required"`
	}
	bind := func(body string, dst any) error {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		return c.ShouldBindWith(dst, JSONBinding{})
	}
	var got input
	require.NoError(t, bind(`{"id":"18446744073709551615"} {}`, &got))
	require.Equal(t, ^types.JSONUint64(0), got.ID)
	require.ErrorIs(t, bind("", new(input)), io.EOF)
	require.ErrorAs(t, bind(`{"id":`, new(input)), new(*jsontext.SyntacticError))
	require.ErrorAs(t, bind(`{"id":123}`, new(input)), new(*jsonV2.SemanticError))
	require.ErrorAs(t, bind(`{}`, new(input)), new(validator.ValidationErrors))
	require.ErrorAs(t, bind(`[{}]`, new([]input)), new(binding.SliceValidationError))
}

func TestDecryptedBodyUsesV2Errors(t *testing.T) {
	cert, key := generateTestCertECDSA(t)
	for _, input := range []string{`{"count":"bad"}`, `{"id":123}`} {
		data, _, err := EncryptJSON(jsontext.Value(input), cert)
		require.NoError(t, err)
		type payload struct {
			Count int              `json:"count"`
			ID    types.JSONUint64 `json:"id"`
		}
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
		err = DecryptAndSetBodyV2[payload](c, &SignOptions{EncryptedData: data, CertKey: key})
		require.ErrorAs(t, err, new(*jsonV2.SemanticError))
	}
}

// 新接口采用 v2 的空切片和 omitempty 语义，金额和 ID 继续按十进制字符串传输。
func TestEncryptedJSONV2RoundTrip(t *testing.T) {
	cert, key := generateTestCertECDSA(t)
	type payload struct {
		ID      types.JSONUint64 `json:"id"`
		Amount  types.JSONInt64  `json:"amount"`
		Items   []string         `json:"items"`
		Enabled bool             `json:"enabled,omitempty"`
	}
	value := payload{ID: ^types.JSONUint64(0), Amount: 101}
	encrypted, _, err := EncryptJSONV2(value, cert)
	require.NoError(t, err)
	var raw jsontext.Value
	require.NoError(t, DecryptJSONV2(encrypted, key, &raw))
	require.JSONEq(t, `{"id":"18446744073709551615","amount":"101","items":[],"enabled":false}`, string(raw))

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	require.NoError(t, DecryptAndSetBodyV2[payload](c, &SignOptions{EncryptedData: encrypted, CertKey: key}))
	var got payload
	require.NoError(t, c.ShouldBindWith(&got, JSONBinding{}))
	require.Equal(t, value.ID, got.ID)
	require.Equal(t, value.Amount, got.Amount)
	require.NotNil(t, got.Items)
}
