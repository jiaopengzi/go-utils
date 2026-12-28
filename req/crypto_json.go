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
	"errors"
	"fmt"

	"github.com/jiaopengzi/cert/core"
	utilC "github.com/jiaopengzi/cert/utils"

	"github.com/jiaopengzi/go-utils"
)

// EncryptJSON 使用证书 certPEM 加密任意结构体 data, 并返回 Base64 编码的密文和 nonce.
// 如果 data 为 nil, 则返回空密文和有效的 nonce.
func EncryptJSON(data any, certPEM string) (string, string, error) {
	return encryptJSON(data, certPEM, jsonV1.DefaultOptionsV1())
}

// EncryptJSONV2 按 JSON v2 规则编码明文，使用与原接口相同的加密和传输格式。
func EncryptJSONV2(data any, certPEM string) (string, string, error) {
	return encryptJSON(data, certPEM, jsonV2.DefaultOptionsV2())
}

func encryptJSON(data any, certPEM string, opts jsonV2.Options) (string, string, error) {
	// 如果 data 为 nil, 生成 nonce 并返回空密文.
	if utils.IsInterfaceNil(data) {
		nonce, errN := utilC.GenerateGCMNonce()
		if errN != nil {
			return "", "", fmt.Errorf("generate nonce: %w", errN)
		}

		return "", base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(nonce), nil
	}

	jsonBytes, err := jsonV2.Marshal(data, opts)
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

// DecryptJSON 保留既有调用方的字段合并、字符串标签及错误类型。新请求使用 DecryptJSONV2。
func DecryptJSON(encryptedB64, keyPEM string, dst any) error {
	return decryptJSON(encryptedB64, keyPEM, dst, jsonV1.DefaultOptionsV1())
}

// DecryptJSONV2 将密文解密到 dst，保留 JSON v2 的语法和语义错误。
func DecryptJSONV2(encryptedB64, keyPEM string, dst any) error {
	return decryptJSON(encryptedB64, keyPEM, dst, jsonV2.DefaultOptionsV2())
}

// IsJSONTypeError 识别两代解密接口的字段类型错误，兼容调用方逐步升级。
func IsJSONTypeError(err error) bool {
	if _, ok := errors.AsType[*jsonV2.SemanticError](err); ok {
		return true
	}
	_, ok := errors.AsType[*jsonV1.UnmarshalTypeError](err)
	return ok
}

func decryptJSON(encryptedB64, keyPEM string, dst any, opts jsonV2.Options) error {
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

	return jsonV2.Unmarshal(jsonBytes, dst, opts)
}
