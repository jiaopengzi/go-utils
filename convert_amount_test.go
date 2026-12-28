//
// FilePath    : go-utils\convert_amount_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 金额转换精度与边界回归测试。
//

package utils

import (
	"math"
	"testing"
)

func TestYuanFenPrecision(t *testing.T) {
	for i := int64(-10000); i <= 10000; i++ {
		s := Int64FenToStrYuan(i)
		got, err := ParseYuanToFen(s)
		if err != nil || got != i || StrYuanToInt64Fen(s) != i {
			t.Fatalf("%d -> %q -> %d: %v", i, s, got, err)
		}
	}
	for s, want := range map[string]int64{"0": 0, "1.2": 120, "0.29": 29, "0.57": 57, "0.58": 58, "1.13": 113, "-0.01": -1, "+01.10": 110, "92233720368547758.07": math.MaxInt64, "-92233720368547758.08": math.MinInt64} {
		if got, err := ParseYuanToFen(s); err != nil || got != want {
			t.Fatalf("%q -> %d, %v", s, got, err)
		}
	}
	for _, n := range []int64{math.MaxInt64, math.MinInt64} {
		if got, err := ParseYuanToFen(Int64FenToStrYuan(n)); err != nil || got != n {
			t.Fatalf("%d -> %d, %v", n, got, err)
		}
	}
	for _, s := range []string{"", "+", "-", ".01", "1.", "1.001", "1.000", "-1.1-", "12e2", " 2", "NaN", "Inf", "1..0", "92233720368547758.08", "-92233720368547758.09"} {
		if _, err := ParseYuanToFen(s); err == nil || StrYuanToInt64Fen(s) != 0 {
			t.Fatalf("invalid amount accepted: %q", s)
		}
	}
}
