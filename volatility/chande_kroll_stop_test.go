// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package volatility_test

import (
	"testing"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/volatility"
)

func TestChandeKrollStop(t *testing.T) {
	type Data struct {
		High  float64
		Low   float64
		Close float64
		Long  float64
		Short float64
	}

	input, err := helper.ReadFromCsvFile[Data]("testdata/chande_kroll_stop.csv")
	if err != nil {
		t.Fatal(err)
	}

	inputs := helper.Duplicate(input, 5)
	highs := helper.Map(inputs[0], func(d *Data) float64 { return d.High })
	lows := helper.Map(inputs[1], func(d *Data) float64 { return d.Low })
	closings := helper.Map(inputs[2], func(d *Data) float64 { return d.Close })
	expectedLong := helper.Map(inputs[3], func(d *Data) float64 { return d.Long })
	expectedShort := helper.Map(inputs[4], func(d *Data) float64 { return d.Short })

	cks := volatility.NewChandeKrollStop[float64]()
	actualLong, actualShort := cks.Compute(highs, lows, closings)
	actualLong = helper.RoundDigits(actualLong, 2)
	actualShort = helper.RoundDigits(actualShort, 2)

	expectedLong = helper.Skip(expectedLong, cks.IdlePeriod())
	expectedShort = helper.Skip(expectedShort, cks.IdlePeriod())

	err = helper.CheckEquals(actualLong, expectedLong, actualShort, expectedShort)
	if err != nil {
		t.Fatal(err)
	}
}

func TestChandeKrollStopWithParameters(t *testing.T) {
	// The true range is 2 on every bar, so the ATR is 2 once it starts. With p=2,
	// x=1, and q=2, the preliminary stops are the highest high(2) - 2 and the
	// lowest low(2) + 2, smoothed by their highest and lowest over two bars.
	highs := helper.SliceToChan([]float64{11, 12, 13, 14, 13, 12})
	lows := helper.SliceToChan([]float64{9, 10, 11, 12, 11, 10})
	closings := helper.SliceToChan([]float64{10, 11, 12, 13, 12, 11})

	cks := volatility.NewChandeKrollStopWithParameters[float64](2, 1, 2)

	if cks.IdlePeriod() != 3 {
		t.Fatalf("actual %v expected %v", cks.IdlePeriod(), 3)
	}

	actualLong, actualShort := cks.Compute(highs, lows, closings)

	expectedLong := helper.SliceToChan([]float64{12, 12, 12})
	expectedShort := helper.SliceToChan([]float64{12, 13, 12})

	err := helper.CheckEquals(actualLong, expectedLong, actualShort, expectedShort)
	if err != nil {
		t.Fatal(err)
	}
}

func TestChandeKrollStopString(t *testing.T) {
	expected := "CKS(10,3,20)"
	actual := volatility.NewChandeKrollStop[float64]().String()

	if actual != expected {
		t.Fatalf("actual %v expected %v", actual, expected)
	}
}
