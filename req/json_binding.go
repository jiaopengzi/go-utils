//
// FilePath    : go-utils\req\json_binding.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 使用 JSON v2 解码 Gin 请求，复用应用注册的校验器。
//

package req

import (
	"encoding/json/jsontext"
	jsonV2 "encoding/json/v2"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin/binding"
)

// JSONBinding 读取请求体中的第一个 JSON 值，与 Gin 的单次 Decode 保持一致。
type JSONBinding struct{}

func (JSONBinding) Name() string { return "json" }

func (JSONBinding) Bind(r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return errors.New("invalid request")
	}
	dec := jsontext.NewDecoder(r.Body)
	err := jsonV2.UnmarshalDecode(dec, dst, jsonV2.RejectUnknownMembers(binding.EnableDecoderDisallowUnknownFields))
	return validateJSON(dst, err)
}

// BindBody 解码单个 JSON 值，成功后再执行 Gin 的结构体或切片校验。
func (JSONBinding) BindBody(raw []byte, dst any) error {
	err := jsonV2.Unmarshal(raw, dst, jsonV2.RejectUnknownMembers(binding.EnableDecoderDisallowUnknownFields))
	return validateJSON(dst, err)
}

func validateJSON(dst any, err error) error {
	if err != nil {
		return err
	}
	if binding.Validator == nil {
		return nil
	}
	return binding.Validator.ValidateStruct(dst)
}
