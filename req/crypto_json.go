//
// FilePath    : go-utils\req\crypto_json.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 加密和解密 JSON 数据
//

package req

import (
	"encoding/base64"
	jsonV1 "encoding/json"
	jsonV2 "encoding/json/v2"
	"fmt"

	"github.com/jiaopengzi/cert/core"
	utilC "github.com/jiaopengzi/cert/utils"

	"github.com/jiaopengzi/go-utils"
)

// EncryptJSON 使用证书 certPEM 加密任意结构体 data, 并返回 Base64 编码的密文和 nonce.
// 如果 data 为 nil, 则返回空密文和有效的 nonce.
func EncryptJSON(data any, certPEM string) (string, string, error) {
	// 如果 data 为 nil, 生成 nonce 并返回空密文.
	if utils.IsInterfaceNil(data) {
		nonce, errN := utilC.GenerateGCMNonce()
		if errN != nil {
			return "", "", fmt.Errorf("generate nonce: %w", errN)
		}

		return "", base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(nonce), nil
	}

	// 按既有 JSON 格式序列化任意调用方类型, 供旧版本解密端读取.
	jsonBytes, err := jsonV2.Marshal(data, jsonV1.DefaultOptionsV1())
	if err != nil {
		return "", "", fmt.Errorf("marshal json: %w", err)
	}

	// 使用 GCM 加密, nonce 前置到密文中.
	ciphertext, nonce, err := core.EncryptWithCert(certPEM, jsonBytes)
	if err != nil {
		return "", "", fmt.Errorf("encrypt: %w", err)
	}

	// 返回 Base64 编码的密文和 nonce.
	return base64.StdEncoding.EncodeToString(ciphertext), base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(nonce), nil
}

// DecryptJSON 使用证书私钥 keyPEM 解密 Base64 编码的密文 encryptedB64 到目标结构 dst, dst 应为指针类型.
// 如果 encryptedB64 为空字符串, 则直接返回 nil.
func DecryptJSON(encryptedB64, keyPEM string, dst any) error {
	// 如果 dst 不是指针类型, 返回错误.
	if !utils.IsPointer(dst) {
		return fmt.Errorf("dst %T must be a pointer", dst)
	}

	// 如果密文为空, 直接返回 nil.
	if encryptedB64 == "" {
		return nil
	}

	// 将 Base64 编码的密文解码为字节切片.
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedB64)
	if err != nil {
		return fmt.Errorf("base64 decode: %w", err)
	}

	// 使用 GCM 解密, nonce 从密文前缀提取.
	jsonBytes, err := core.DecryptWithKey(keyPEM, ciphertext)
	if err != nil {
		return fmt.Errorf("decrypt: %w", err)
	}

	// 保留既有解码语义及错误类型, 兼容旧密文和依赖字段类型错误的调用方.
	return jsonV2.Unmarshal(jsonBytes, dst, jsonV1.DefaultOptionsV1())
}
