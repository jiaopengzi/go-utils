//
// FilePath    : go-utils\pay\wechat_notify_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 使用本机临时密钥校验微信 SDK 支付和退款通知。
//

package pay

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	wechatUtils "github.com/wechatpay-apiv3/wechatpay-go/utils"
)

// 仅替换平台公钥来源，SDK 的签名校验、解密、字段转换全部走正式路径。
func TestWeChatSDKNotifications(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const serial = "fixture-platform"
	key := make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		t.Fatal(err)
	}
	handler, err := notify.NewRSANotifyHandler(string(key), verifiers.NewSHA256WithRSAPubkeyVerifier(serial, privateKey.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	request := func(kind, plain string) *http.Request {
		t.Helper()
		nonce := rand.Text()[:aead.NonceSize()]
		sealed := aead.Seal(nil, []byte(nonce), []byte(plain), []byte("fixture"))
		body, marshalErr := json.Marshal(map[string]any{
			"id": rand.Text(), "event_type": kind, "resource_type": "encrypt-resource",
			"resource": map[string]string{"algorithm": "AEAD_AES_256_GCM", "associated_data": "fixture", "nonce": nonce, "ciphertext": base64.StdEncoding.EncodeToString(sealed)},
		})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		headerNonce := rand.Text()
		signature, signErr := wechatUtils.SignSHA256WithRSA(timestamp+"\n"+headerNonce+"\n"+string(body)+"\n", privateKey)
		if signErr != nil {
			t.Fatal(signErr)
		}
		r := httptest.NewRequest(http.MethodPost, "/notify", bytes.NewReader(body))
		r.Header.Set("Wechatpay-Timestamp", timestamp)
		r.Header.Set("Wechatpay-Nonce", headerNonce)
		r.Header.Set("Wechatpay-Serial", serial)
		r.Header.Set("Wechatpay-Signature", signature)
		return r
	}
	w := &WeChatPay{Conf: &WeChatPayConfig{AppID: "test-app", MchID: "test-mch"}}
	const payment = `{"appid":"test-app","mchid":"test-mch","out_trade_no":"101","transaction_id":"tx","trade_type":"NATIVE","trade_state":"SUCCESS","amount":{"total":100}}`
	ok, paid, err := w.parsePaymentNotification(handler, request("TRANSACTION.SUCCESS", payment))
	if !ok || err != nil || paid == nil || paid.TransactionID != "tx" {
		t.Fatalf("payment result: %v", err)
	}
	if valid, _, validateErr := w.ValidateNotifyPayment(paid, 101, 100); !valid || validateErr != nil {
		t.Fatal(validateErr)
	}
	const refund = `{"mchid":"%s","out_trade_no":"101","out_refund_no":"202","transaction_id":"tx","refund_id":"provider-202","refund_status":"%s","amount":{"total":100,"refund":29}}`
	for status, want := range map[string]RefundStatus{"SUCCESS": RefundStatusSuccess, "CLOSED": RefundStatusClosed, "ABNORMAL": RefundStatusFailed} {
		accepted, result, parseErr := w.parseRefundNotification(handler, request("REFUND."+status, fmt.Sprintf(refund, "test-mch", status)))
		if !accepted || parseErr != nil || result == nil || result.Status != want || result.OrderID != 101 || result.RefundID != 202 || result.TransactionID != "tx" || result.RefundTransactionID != "provider-202" || result.TotalAmount != 100 || result.RefundAmount != 29 {
			t.Fatalf("refund %s: %v", status, parseErr)
		}
	}
	if accepted, _, parseErr := w.parseRefundNotification(handler, request("REFUND.SUCCESS", fmt.Sprintf(refund, "other", "SUCCESS"))); accepted || parseErr == nil {
		t.Fatal("accepted unrelated merchant")
	}
}
