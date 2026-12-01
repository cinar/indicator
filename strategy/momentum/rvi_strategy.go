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

// RviStrategy generates buy/sell/hold signals based on Relative Vigor Index (RVI)
// crossovers with its signal line.
type RviStrategy struct {
	Rvi *momentum.Rvi[float64]
}

// NewRviStrategy initializes a new RviStrategy with default parameters.
func NewRviStrategy() *RviStrategy {
	return &RviStrategy{
		Rvi: momentum.NewRvi[float64](),
	}
}

// Name returns the name of the strategy.
func (*RviStrategy) Name() string {
	return "RVI Strategy"
}

// String returns the string representation of the strategy.
func (s *RviStrategy) String() string {
	return s.Name()
}

// ComputeWithContext processes asset snapshots and emits Buy/Sell/Hold actions.
func (s *RviStrategy) ComputeWithContext(ctx context.Context, snapshots <-chan *asset.Snapshot) <-chan strategy.Action {
	opens := make(chan float64, cap(snapshots))
	highs := make(chan float64, cap(snapshots))
	lows := make(chan float64, cap(snapshots))
	closings := make(chan float64, cap(snapshots))

	go func() {
		defer close(opens)
		defer close(highs)
		defer close(lows)
		defer close(closings)

		for {
			select {
			case <-ctx.Done():
				return
			case snap, ok := <-snapshots:
				if !ok {
					return
				}
				opens <- snap.Open
				highs <- snap.High
				lows <- snap.Low
				closings <- snap.Close
			}
		}
	}()

	rviCh, signalCh := s.Rvi.ComputeWithContext(ctx, opens, highs, lows, closings)

	actions := make(chan strategy.Action, cap(snapshots))

	go func() {
		defer close(actions)

		var prevDiff float64
		hasPrev := false

		for {
			var rviVal, sigVal float64
			var ok bool

			select {
			case <-ctx.Done():
				return
			case rviVal, ok = <-rviCh:
				if !ok {
					return
				}
			}

			select {
			case <-ctx.Done():
				return
			case sigVal, ok = <-signalCh:
				if !ok {
					return
				}
			}

			diff := rviVal - sigVal
			action := strategy.Hold
			if hasPrev {
				if prevDiff <= 0 && diff > 0 {
					action = strategy.Buy
				} else if prevDiff >= 0 && diff < 0 {
					action = strategy.Sell
				}
			}
			prevDiff = diff
			hasPrev = true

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
func (s *RviStrategy) Compute(snapshots <-chan *asset.Snapshot) <-chan strategy.Action {
	return s.ComputeWithContext(context.Background(), snapshots)
}

// Report generates an illustrative report for the RVI strategy.
func (s *RviStrategy) Report(c <-chan *asset.Snapshot) *helper.Report {
	return helper.NewReport(s.Name(), asset.SnapshotsAsDates(c))
}
