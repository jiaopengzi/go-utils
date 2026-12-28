//
// FilePath    : go-utils\pay\wechat_refund_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 微信退款响应关联校验。
//

package pay

import (
	"testing"

	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
)

func TestWechatRefundFields(t *testing.T) {
	var data refunddomestic.Refund
	if checkRefundFields(nil, 1, 2) == nil || checkRefundFields(&data, 1, 2) == nil {
		t.Fatal("accepted missing refund fields")
	}
	state := refunddomestic.STATUS_PROCESSING
	a, b, c, d := "1", "2", "transaction", "refund"
	total, refund := int64(100), int64(29)
	data = refunddomestic.Refund{OutTradeNo: &a, OutRefundNo: &b, TransactionId: &c, RefundId: &d, Status: &state, Amount: &refunddomestic.Amount{Total: &total, Refund: &refund}}
	if err := checkRefundFields(&data, 1, 2); err != nil {
		t.Fatal(err)
	}
	if checkRefundFields(&data, 3, 2) == nil || checkRefundFields(&data, 1, 3) == nil {
		t.Fatal("wrong refund association accepted")
	}
	data.OutRefundNo = nil
	if checkRefundFields(&data, 1, 2) == nil {
		t.Fatal("missing refund id accepted")
	}
}
