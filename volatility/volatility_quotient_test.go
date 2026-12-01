// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package volatility_test

import (
	"context"
	"math"
	"testing"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/volatility"
)

func TestVolatilityQuotient(t *testing.T) {
	highs := []float64{12, 14, 15, 16}
	lows := []float64{10, 11, 12, 13}
	closings := []float64{11, 13, 14, 15}
	// TRs (from index 1):
	// i=1: max(14-11=3, |14-11|=3, |11-11|=0) = 3, ratio = 3/13
	// i=2: max(15-12=3, |15-13|=2, |12-13|=1) = 3, ratio = 3/14
	// i=3: max(16-13=3, |16-14|=2, |13-14|=1) = 3, ratio = 3/15 = 0.2
	// SMA(period=2):
	// (3/13 + 3/14)/2 = 0.22252747...
	// (3/14 + 0.2)/2  = 0.20714285...
	expected := []float64{
		(3.0/13.0 + 3.0/14.0) / 2.0,
		(3.0/14.0 + 3.0/15.0) / 2.0,
	}

	vq := volatility.NewVolatilityQuotientWithPeriod[float64](2)
	actual := helper.ChanToSlice(vq.Compute(
		helper.SliceToChan(highs),
		helper.SliceToChan(lows),
		helper.SliceToChan(closings),
	))

	if len(actual) != len(expected) {
		t.Fatalf("expected %d values, got %d: %v", len(expected), len(actual), actual)
	}
	for i := range expected {
		if math.Abs(actual[i]-expected[i]) > 0.0001 {
			t.Errorf("at index %d: expected %f, got %f", i, expected[i], actual[i])
		}
	}
}

func TestVolatilityQuotientZeroClose(t *testing.T) {
	highs := []float64{10, 12, 14}
	lows := []float64{8, 10, 12}
	closings := []float64{9, 0, 13}

	vq := volatility.NewVolatilityQuotientWithPeriod[float64](2)
	actual := helper.ChanToSlice(vq.Compute(
		helper.SliceToChan(highs),
		helper.SliceToChan(lows),
		helper.SliceToChan(closings),
	))
	if len(actual) != 1 {
		t.Fatalf("expected 1 value, got %d", len(actual))
	}
}

func TestVolatilityQuotientEmptyAndCancel(t *testing.T) {
	vq := volatility.NewVolatilityQuotient[float64]()
	if vq.String() != "VQ(20)" {
		t.Errorf("expected VQ(20), got %s", vq.String())
	}
	if vq.IdlePeriod() != 20 {
		t.Errorf("expected IdlePeriod 20, got %d", vq.IdlePeriod())
	}

	empty := helper.ChanToSlice(vq.Compute(
		helper.SliceToChan([]float64{}),
		helper.SliceToChan([]float64{}),
		helper.SliceToChan([]float64{}),
	))
	if len(empty) != 0 {
		t.Errorf("expected empty slice, got %v", empty)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled := helper.ChanToSlice(vq.ComputeWithContext(
		ctx,
		helper.SliceToChan([]float64{10, 12}),
		helper.SliceToChan([]float64{8, 10}),
		helper.SliceToChan([]float64{9, 11}),
	))
	if len(cancelled) != 0 {
		t.Errorf("expected empty slice on cancelled context, got %v", cancelled)
	}
}
