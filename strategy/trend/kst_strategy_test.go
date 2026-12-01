// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package trend_test

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/cinar/indicator/v2/asset"
	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/strategy"
	trendstrategy "github.com/cinar/indicator/v2/strategy/trend"
)

func makeSnapshots(prices []float64) <-chan *asset.Snapshot {
	ch := make(chan *asset.Snapshot, len(prices))
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, p := range prices {
		ch <- &asset.Snapshot{
			Date:  base.AddDate(0, 0, i),
			Close: p,
		}
	}
	close(ch)
	return ch
}

func TestKstStrategy(t *testing.T) {
	s := trendstrategy.NewKstStrategy()
	if s.Name() != "KST Strategy" || s.String() != "KST Strategy" {
		t.Fatalf("unexpected name/string: %s / %s", s.Name(), s.String())
	}
	if s.Report(nil) == nil {
		t.Fatal("expected non-nil report")
	}

	// Generate oscillating prices long enough for KST + 9-period SMA signal crossovers.
	prices := make([]float64, 120)
	for i := range prices {
		prices[i] = 100.0 + 20.0*math.Sin(float64(i)*0.25)
	}

	actions := helper.ChanToSlice(s.Compute(makeSnapshots(prices)))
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

func TestKstStrategyEmptyAndCancel(t *testing.T) {
	s := trendstrategy.NewKstStrategy()

	empty := helper.ChanToSlice(s.Compute(makeSnapshots(nil)))
	if len(empty) != 0 {
		t.Errorf("expected empty actions, got %v", empty)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled := helper.ChanToSlice(s.ComputeWithContext(ctx, makeSnapshots([]float64{100, 101, 102})))
	if len(cancelled) != 0 {
		t.Errorf("expected empty actions on cancelled context, got %v", cancelled)
	}
}
