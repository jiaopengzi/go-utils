//
// FilePath    : go-utils\req\body.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 请求体相关的工具
//

package req

import (
	"bytes"
	jsonV1 "encoding/json"
	jsonV2 "encoding/json/v2"
	"io"

	"github.com/gin-gonic/gin"
)

// BindEncryptedBody 绑定加密的请求体数据
func BindEncryptedBody(c *gin.Context, opt *SignOptions) error {
	// 检查请求体是否为空
	if c.Request.ContentLength <= 0 {
		return nil
	}

	var encryptedData EncryptedData
	if err := c.ShouldBindWith(&encryptedData, JSONBinding{}); err != nil {
		return err
	}

	opt.EncryptedData = encryptedData.CipherText

	return nil
}

// DecryptAndSetBody 保留原始调用方的解码规则和写回格式。
func DecryptAndSetBody[T any](c *gin.Context, opt *SignOptions) error {
	return decryptAndSetBody[T](c, opt, jsonV1.DefaultOptionsV1())
}

// DecryptAndSetBodyV2 使用 v2 解析已验签的请求，仅将 DTO 中的字段写回请求体。
func DecryptAndSetBodyV2[T any](c *gin.Context, opt *SignOptions) error {
	return decryptAndSetBody[T](c, opt, jsonV2.DefaultOptionsV2())
}

func decryptAndSetBody[T any](c *gin.Context, opt *SignOptions, opts jsonV2.Options) error {
	// 无加密数据时跳过
	if opt.EncryptedData == "" {
		return nil
	}

	var decryptedData T

	if err := decryptJSON(opt.EncryptedData, opt.CertKey, &decryptedData, opts); err != nil {
		return err
	}

	jsonData, err := jsonV2.Marshal(&decryptedData, opts)
	if err != nil {
		return err
	}

	// 将解密后的数据写回 body 供后续参数绑定使用
	c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonData))

	return nil
}
