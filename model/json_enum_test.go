//
// FilePath    : go-utils\model\json_enum_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 货币和交易类型的 JSON 格式回归测试.
//

package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCurrencyJSONRepresentation 验证货币枚举的固定输出和既有的输入格式.
func TestCurrencyJSONRepresentation(t *testing.T) {
	currency := CurrencyCNY

	data, err := currency.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, `{"value":1,"label":"￥"}`, string(data))

	for _, tc := range []struct {
		name  string
		input string
		want  Currency
	}{
		{"numeric", `2`, CurrencyUSD},
		{"object", `{"VALUE":3,"label":"忽略传入的标签"}`, CurrencyEUR},
		{"duplicate value", `{"value":1,"value":4}`, CurrencyGBP},
		{"null", `null`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := CurrencyCNY
			require.NoError(t, got.UnmarshalJSON([]byte(tc.input)))
			require.Equal(t, tc.want, got)
		})
	}

	require.Error(t, currency.UnmarshalJSON([]byte(`{"value":"1"}`)))
	require.Equal(t, CurrencyCNY, currency)
}

// TestTransactionTypeJSONRepresentation 验证交易枚举的固定输出和既有的输入格式.
func TestTransactionTypeJSONRepresentation(t *testing.T) {
	transaction := TransactionTypeReward

	data, err := transaction.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, `{"value":1,"label":"奖励"}`, string(data))

	for _, tc := range []struct {
		name  string
		input string
		want  TransactionType
	}{
		{"numeric", `2`, TransactionTypeRecharge},
		{"object", `{"VALUE":3,"label":"忽略传入的标签"}`, TransactionTypeConsume},
		{"duplicate value", `{"value":1,"value":4}`, TransactionTypeRefund},
		{"null", `null`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := TransactionTypeReward
			require.NoError(t, got.UnmarshalJSON([]byte(tc.input)))
			require.Equal(t, tc.want, got)
		})
	}

	require.Error(t, transaction.UnmarshalJSON([]byte(`"1"`)))
	require.Equal(t, TransactionTypeReward, transaction)
}
