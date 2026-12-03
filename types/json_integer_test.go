//
// FilePath    : go-utils\types\json_integer_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : JSON 整数和整数切片的字符串格式回归测试.
//

package types

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestJSONIntegerStrings 验证整数使用十进制字符串传输, 且保留空值和溢出的处理规则.
func TestJSONIntegerStrings(t *testing.T) {
	signed := JSONInt64(math.MinInt64)
	unsigned := JSONUint64(math.MaxUint64)

	signedJSON, err := signed.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, `"-9223372036854775808"`, string(signedJSON))

	unsignedJSON, err := unsigned.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, `"18446744073709551615"`, string(unsignedJSON))

	require.NoError(t, signed.UnmarshalJSON(signedJSON))
	require.NoError(t, unsigned.UnmarshalJSON(unsignedJSON))
	require.Equal(t, JSONInt64(math.MinInt64), signed)
	require.Equal(t, JSONUint64(math.MaxUint64), unsigned)

	require.Error(t, signed.UnmarshalJSON([]byte(`"9223372036854775808"`)))
	require.Error(t, unsigned.UnmarshalJSON([]byte(`"-1"`)))
	require.Error(t, signed.UnmarshalJSON([]byte(`1`)))
	require.Error(t, unsigned.UnmarshalJSON([]byte(`1`)))
	require.Equal(t, JSONInt64(math.MinInt64), signed)
	require.Equal(t, JSONUint64(math.MaxUint64), unsigned)

	require.NoError(t, signed.UnmarshalJSON([]byte(`""`)))
	require.NoError(t, unsigned.UnmarshalJSON([]byte(`null`)))
	require.Zero(t, signed)
	require.Zero(t, unsigned)
}

// TestJSONIntegerSliceStrings 验证整数切片如何编码空切片以及解码空元素和大整数.
func TestJSONIntegerSliceStrings(t *testing.T) {
	var signed JSONInt64Slice
	var unsigned JSONUint64Slice

	signedJSON, err := signed.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, "[]", string(signedJSON))

	unsignedJSON, err := unsigned.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, "[]", string(unsignedJSON))

	require.NoError(t, signed.UnmarshalJSON([]byte(`["-1",null,"","9223372036854775807"]`)))
	require.NoError(t, unsigned.UnmarshalJSON([]byte(`["1",null,"","18446744073709551615"]`)))
	require.Equal(t, JSONInt64Slice{-1, 0, 0, math.MaxInt64}, signed)
	require.Equal(t, JSONUint64Slice{1, 0, 0, math.MaxUint64}, unsigned)

	signedJSON, err = signed.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, `["-1","0","0","9223372036854775807"]`, string(signedJSON))

	unsignedJSON, err = unsigned.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, `["1","0","0","18446744073709551615"]`, string(unsignedJSON))

	require.Error(t, signed.UnmarshalJSON([]byte(`["2","overflow"]`)))
	require.Error(t, unsigned.UnmarshalJSON([]byte(`["2",-1]`)))
	require.Equal(t, JSONInt64Slice{-1, 0, 0, math.MaxInt64}, signed)
	require.Equal(t, JSONUint64Slice{1, 0, 0, math.MaxUint64}, unsigned)

	require.NoError(t, signed.UnmarshalJSON([]byte(`null`)))
	require.NoError(t, unsigned.UnmarshalJSON([]byte(`null`)))
	require.Equal(t, JSONInt64Slice{}, signed)
	require.Equal(t, JSONUint64Slice{}, unsigned)
}
