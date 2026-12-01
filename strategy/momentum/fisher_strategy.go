// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package momentum

import (
	"context"

	"github.com/cinar/indicator/v2/asset"
	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/momentum"
	"github.com/cinar/indicator/v2/strategy"
)

// FisherStrategy generates buy/sell/hold signals based on Fisher Transform
// crossovers with its 1-period lagged signal line.
type FisherStrategy struct {
	Fisher *momentum.Fisher[float64]
}

// NewFisherStrategy initializes a new FisherStrategy with default parameters.
func NewFisherStrategy() *FisherStrategy {
	return &FisherStrategy{
		Fisher: momentum.NewFisher[float64](),
	}
}

// Name returns the name of the strategy.
func (*FisherStrategy) Name() string {
	return "Fisher Transform Strategy"
}

// String returns the string representation of the strategy.
func (s *FisherStrategy) String() string {
	return s.Name()
}

// ComputeWithContext processes asset snapshots and emits Buy/Sell/Hold actions.
func (s *FisherStrategy) ComputeWithContext(ctx context.Context, snapshots <-chan *asset.Snapshot) <-chan strategy.Action {
	closings := asset.SnapshotsAsClosingsWithContext(ctx, snapshots)
	fisherCh := s.Fisher.ComputeWithContext(ctx, closings)

	actions := make(chan strategy.Action, cap(snapshots))

	go func() {
		defer close(actions)

		var prevFisher, prevDiff float64
		count := 0

		for {
			var val float64
			var ok bool

			select {
			case <-ctx.Done():
				return
			case val, ok = <-fisherCh:
				if !ok {
					return
				}
			}

			action := strategy.Hold
			if count >= 1 {
				diff := val - prevFisher
				if count >= 2 {
					if prevDiff <= 0 && diff > 0 {
						action = strategy.Buy
					} else if prevDiff >= 0 && diff < 0 {
						action = strategy.Sell
					}
				}
				prevDiff = diff
			}
			prevFisher = val
			count++

			select {
			case <-ctx.Done():
				return
			case actions <- action:
			}
		}
	}()

	return actions
}

// Compute wraps ComputeWithContext for backwards compatibility.
func (s *FisherStrategy) Compute(snapshots <-chan *asset.Snapshot) <-chan strategy.Action {
	return s.ComputeWithContext(context.Background(), snapshots)
}

// Report generates an illustrative report for the Fisher Transform strategy.
func (s *FisherStrategy) Report(c <-chan *asset.Snapshot) *helper.Report {
	return helper.NewReport(s.Name(), asset.SnapshotsAsDates(c))
}
