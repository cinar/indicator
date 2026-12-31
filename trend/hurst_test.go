// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package trend_test

import (
	"context"
	"testing"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/trend"
)

func TestHurstTrending(t *testing.T) {
	h := trend.NewHurstWithPeriod[float64](32)
	if h.String() != "Hurst(32)" {
		t.Fatalf("expected Hurst(32), got %s", h.String())
	}
	if h.IdlePeriod() != 31 {
		t.Fatalf("expected IdlePeriod 31, got %d", h.IdlePeriod())
	}

	// Strongly trending series should yield H > 0.5
	series := make([]float64, 40)
	for i := range series {
		series[i] = float64(i * 2)
	}

	actual := helper.ChanToSlice(h.Compute(helper.SliceToChan(series)))
	if len(actual) != 9 {
		t.Fatalf("expected 9 values, got %d", len(actual))
	}
	for i, v := range actual {
		if v <= 0.5 {
			t.Errorf("at index %d: expected trending H > 0.5, got %f", i, v)
		}
	}
}

func TestHurstEmptyAndCancel(t *testing.T) {
	h := trend.NewHurst[float64]()
	if h.String() != "Hurst(100)" {
		t.Fatalf("expected Hurst(100), got %s", h.String())
	}

	empty := helper.ChanToSlice(h.Compute(helper.SliceToChan([]float64{})))
	if len(empty) != 0 {
		t.Errorf("expected empty slice, got %v", empty)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled := helper.ChanToSlice(h.ComputeWithContext(ctx, helper.SliceToChan([]float64{1, 2, 3})))
	if len(cancelled) != 0 {
		t.Errorf("expected empty slice on cancelled context, got %v", cancelled)
	}
}
