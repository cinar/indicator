// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package momentum_test

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/cinar/indicator/v2/asset"
	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/strategy"
	momentumstrategy "github.com/cinar/indicator/v2/strategy/momentum"
)

func makeOhlcSnapshots(n int) <-chan *asset.Snapshot {
	ch := make(chan *asset.Snapshot, n)
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		delta := 5.0 * math.Sin(float64(i)*0.4)
		open := 100.0
		close := open + delta
		high := math.Max(open, close) + 2.0
		low := math.Min(open, close) - 2.0
		ch <- &asset.Snapshot{
			Date:  base.AddDate(0, 0, i),
			Open:  open,
			High:  high,
			Low:   low,
			Close: close,
		}
	}
	close(ch)
	return ch
}

func TestRviStrategy(t *testing.T) {
	s := momentumstrategy.NewRviStrategy()
	if s.Name() != "RVI Strategy" || s.String() != "RVI Strategy" {
		t.Fatalf("unexpected name/string: %s / %s", s.Name(), s.String())
	}
	if s.Report(nil) == nil {
		t.Fatal("expected non-nil report")
	}

	actions := helper.ChanToSlice(s.Compute(makeOhlcSnapshots(60)))
	if len(actions) == 0 {
		t.Fatal("expected non-empty actions")
	}

	var buys, sells, holds int
	for _, a := range actions {
		switch a {
		case strategy.Buy:
			buys++
		case strategy.Sell:
			sells++
		case strategy.Hold:
			holds++
		}
	}
	if buys == 0 || sells == 0 || holds == 0 {
		t.Errorf("expected buys, sells, and holds; got buys=%d sells=%d holds=%d", buys, sells, holds)
	}
}

func TestRviStrategyEmptyAndCancel(t *testing.T) {
	s := momentumstrategy.NewRviStrategy()

	empty := helper.ChanToSlice(s.Compute(makeOhlcSnapshots(0)))
	if len(empty) != 0 {
		t.Errorf("expected empty actions, got %v", empty)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled := helper.ChanToSlice(s.ComputeWithContext(ctx, makeOhlcSnapshots(10)))
	if len(cancelled) != 0 {
		t.Errorf("expected empty actions on cancelled context, got %v", cancelled)
	}
}
