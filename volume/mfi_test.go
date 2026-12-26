// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package volume_test

import (
	"testing"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/volume"
)

func TestMfi(t *testing.T) {
	type MfiData struct {
		High   float64
		Low    float64
		Close  float64
		Volume int64
		Mfi    float64
	}

	input, err := helper.ReadFromCsvFile[MfiData]("testdata/mfi.csv")
	if err != nil {
		t.Fatal(err)
	}

	inputs := helper.Duplicate(input, 5)
	highs := helper.Map(inputs[0], func(m *MfiData) float64 { return m.High })
	lows := helper.Map(inputs[1], func(m *MfiData) float64 { return m.Low })
	closings := helper.Map(inputs[2], func(m *MfiData) float64 { return m.Close })
	volumes := helper.Map(inputs[3], func(m *MfiData) float64 { return float64(m.Volume) })
	expected := helper.Map(inputs[4], func(m *MfiData) float64 { return m.Mfi })

	mfi := volume.NewMfi[float64]()
	actual := helper.RoundDigits(mfi.Compute(highs, lows, closings, volumes), 2)
	expected = helper.Skip(expected, mfi.IdlePeriod())

	err = helper.CheckEquals(actual, expected)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMfiString(t *testing.T) {
	expected := "MFI(14)"
	actual := volume.NewMfi[float64]().String()

	if actual != expected {
		t.Fatalf("actual %v expected %v", actual, expected)
	}
}

func TestMfiNoMoneyFlow(t *testing.T) {
	size := 30
	prices := make([]float64, size)
	moving := make([]float64, size)
	zeros := make([]float64, size)
	for i := range prices {
		prices[i] = 100
		moving[i] = 100 + float64(i%5)
	}

	ones := make([]float64, size)
	for i := range ones {
		ones[i] = 1000
	}

	mfi := volume.NewMfi[float64]()

	// Flat price, so no positive or negative flow.
	flat := helper.ChanToSlice(mfi.Compute(helper.SliceToChan(prices), helper.SliceToChan(prices), helper.SliceToChan(prices), helper.SliceToChan(ones)))
	// Moving price, but zero volume.
	noVolume := helper.ChanToSlice(mfi.Compute(helper.SliceToChan(moving), helper.SliceToChan(moving), helper.SliceToChan(moving), helper.SliceToChan(zeros)))

	for _, actual := range [][]float64{flat, noVolume} {
		if len(actual) == 0 {
			t.Fatal("no values")
		}

		for _, v := range actual {
			if v != 50 {
				t.Fatalf("actual %v expected %v", v, 50.0)
			}
		}
	}
}
