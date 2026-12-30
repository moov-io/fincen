// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package fincen_test

import (
	"testing"

	"github.com/moov-io/fincen"
	"github.com/stretchr/testify/require"
)

func TestPrimitives(t *testing.T) {

	t.Run("DateYYYYMMDDType", func(t *testing.T) {
		for _, value := range []string{"20170101", "19991231"} {
			require.NoError(t, fincen.DateYYYYMMDDType(value).Validate(), value)
		}

		for _, value := range []string{"", "201701011", "x20170101", "20170101x", "20170101\n", "20171301", "20170132"} {
			require.EqualError(t, fincen.DateYYYYMMDDType(value).Validate(), "The DateYYYYMMDDType has invalid value", value)
		}
	})

	t.Run("DateYYYYMMDDOrBlankType", func(t *testing.T) {
		for _, value := range []string{"", "20170101"} {
			require.NoError(t, fincen.DateYYYYMMDDOrBlankType(value).Validate(), value)
		}

		for _, value := range []string{"garbage", "201701011", "x20170101", "20170101x", "20170001", "20170100"} {
			require.EqualError(t, fincen.DateYYYYMMDDOrBlankType(value).Validate(), "The DateYYYYMMDDOrBlankType has invalid value", value)
		}
	})

	t.Run("DateYYYYMMDDOrBlankTypeDOB", func(t *testing.T) {
		for _, value := range []string{"", "20170101", "20170000", "20170100", "20170001"} {
			require.NoError(t, fincen.DateYYYYMMDDOrBlankTypeDOB(value).Validate(), value)
		}

		for _, value := range []string{"garbage", "201701011", "x20170101", "20170101x", "20171301", "20170132"} {
			require.EqualError(t, fincen.DateYYYYMMDDOrBlankTypeDOB(value).Validate(), "The DateYYYYMMDDOrBlankTypeDOB has invalid value", value)
		}
	})

	t.Run("DateYYYYType", func(t *testing.T) {
		for _, value := range []string{"1999", "2017"} {
			require.NoError(t, fincen.DateYYYYType(value).Validate(), value)
		}

		for _, value := range []string{"", "20175", "x2017", "2017x", "1899", "2100"} {
			require.EqualError(t, fincen.DateYYYYType(value).Validate(), "The DateYYYYType has invalid value", value)
		}
	})

	t.Run("ValidateTimeDataOrBlankType", func(t *testing.T) {
		for _, value := range []string{"", "00:00:00", "23:59:59"} {
			require.NoError(t, fincen.ValidateTimeDataOrBlankType(value).Validate(), value)
		}

		for _, value := range []string{"not a time", "10:15:300", "x10:15:30", "10:15:30x", "24:00:00", "10:60:00"} {
			require.EqualError(t, fincen.ValidateTimeDataOrBlankType(value).Validate(), "The TimeDataOrBlankType has invalid value", value)
		}
	})

}
