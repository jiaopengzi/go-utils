//
// FilePath    : go-utils\pay\alipay_refund_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 验证支付宝退款的申请号与分值。
//

package pay

import "testing"

func TestAlipayRefundRequest(t *testing.T) {
	for _, tc := range []struct {
		amount int64
		want   string
	}{{29, "0.29"}, {57, "0.57"}, {113, "1.13"}} {
		p, err := alipayRefundRequest(101, 203, 113, tc.amount, "test")
		if err != nil || p.OutRequestNo != "203" || p.OutTradeNo != "101" || p.RefundAmount != tc.want {
			t.Fatalf("refund %d: %+v, %v", tc.amount, p, err)
		}
	}
	for _, amount := range []int64{-1, 0, 114} {
		if _, err := alipayRefundRequest(101, 203, 113, amount, "test"); err == nil {
			t.Errorf("unexpected amount %d", amount)
		}
	}
	if _, err := alipayRefundRequest(101, 0, 113, 113, "test"); err == nil {
		t.Error("missing refund number accepted")
	}
}
