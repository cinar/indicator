// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package trend

import (
	"context"

	"github.com/cinar/indicator/v2/asset"
	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/strategy"
	"github.com/cinar/indicator/v2/trend"
)

const (
	// DefaultKstSignalPeriod is the default SMA signal period for the KST strategy.
	DefaultKstSignalPeriod = 9
)

// KstStrategy generates buy/sell/hold signals based on Know Sure Thing (KST)
// crossovers with its signal line.
type KstStrategy struct {
	Kst          *trend.Kst[float64]
	SignalPeriod int
}

// NewKstStrategy initializes a new KstStrategy with default parameters.
func NewKstStrategy() *KstStrategy {
	return &KstStrategy{
		Kst:          trend.NewKst[float64](),
		SignalPeriod: DefaultKstSignalPeriod,
	}
}

// Name returns the name of the strategy.
func (*KstStrategy) Name() string {
	return "KST Strategy"
}

// String returns the string representation of the strategy.
func (s *KstStrategy) String() string {
	return s.Name()
}

// ComputeWithContext processes asset snapshots and emits Buy/Sell/Hold actions.
func (s *KstStrategy) ComputeWithContext(ctx context.Context, snapshots <-chan *asset.Snapshot) <-chan strategy.Action {
	closings := asset.SnapshotsAsClosingsWithContext(ctx, snapshots)
	kstCh, signalCh := s.Kst.ComputeWithContext(ctx, closings)

	actions := make(chan strategy.Action, cap(snapshots))

	go func() {
		defer close(actions)

		var prevDiff float64
		hasPrev := false

		for {
			var kstVal, sigVal float64
			var ok bool

			select {
			case <-ctx.Done():
				return
			case kstVal, ok = <-kstCh:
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

			diff := kstVal - sigVal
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
func (s *KstStrategy) Compute(snapshots <-chan *asset.Snapshot) <-chan strategy.Action {
	return s.ComputeWithContext(context.Background(), snapshots)
}

// Report generates an illustrative report for the KST strategy.
func (s *KstStrategy) Report(c <-chan *asset.Snapshot) *helper.Report {
	return helper.NewReport(s.Name(), asset.SnapshotsAsDates(c))
}
