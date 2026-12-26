// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package momentum

import (
	"context"
	"fmt"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/trend"
)

const (
	// DefaultWilliamsRPeriod is the default period for the Williams R.
	DefaultWilliamsRPeriod = 14
)

// WilliamsR represents the configuration parameter for calculating the Williams %R, or just %R. It is a technical
// analysis oscillator showing the current closing price in relation to the high and low of the past N days (for a
// given N). It was developed by a publisher and promoter of trading materials, Larry Williams. Its purpose is to
// tell whether a stock or commodity market is trading near the high or the low, or somewhere in between, of
// its recent trading range. Buy when -80 and below. Sell when -20 and above.
//
//	WR = (Highest High - Closing) / (Highest High - Lowest Low) * -100.
//
// Example:
//
//	wr := momentum.NewWilliamsR[float64]()
//	values := wr.Compute(highs, lows, closings)
type WilliamsR[T helper.Float] struct {
	// Max is the Moving Max instance.
	Max *trend.MovingMax[T]

	// Min is the Moving Min instance.
	Min *trend.MovingMin[T]
}

// NewWilliamsR function initializes a new Williams R instance.
func NewWilliamsR[T helper.Float]() *WilliamsR[T] {
	return &WilliamsR[T]{
		Max: trend.NewMovingMaxWithPeriod[T](DefaultWilliamsRPeriod),
		Min: trend.NewMovingMinWithPeriod[T](DefaultWilliamsRPeriod),
	}
}

// ComputeWithContext function takes a channel of numbers and computes the Williams R.
func (w *WilliamsR[T]) ComputeWithContext(ctx context.Context, highs, lows, closings <-chan T) <-chan T {
	maxIdlePeriod := w.Max.IdlePeriod()
	minIdlePeriod := w.Min.IdlePeriod()

	highestSplice := helper.DuplicateWithContext(ctx, w.Max.ComputeWithContext(ctx, highs),
		2,
	)

	lowest := w.Min.ComputeWithContext(ctx, lows)

	// Max and Min are independently configurable, so their idle periods may differ. Align both
	// branches on the larger of the two idle periods before combining them.
	if maxIdlePeriod > minIdlePeriod {
		lowest = helper.SkipWithContext(ctx, lowest, maxIdlePeriod-minIdlePeriod)
	} else if minIdlePeriod > maxIdlePeriod {
		highestSplice[0] = helper.SkipWithContext(ctx, highestSplice[0], minIdlePeriod-maxIdlePeriod)
		highestSplice[1] = helper.SkipWithContext(ctx, highestSplice[1], minIdlePeriod-maxIdlePeriod)
	}

	closings = helper.SkipWithContext(ctx, closings, max(maxIdlePeriod, minIdlePeriod))

	return helper.Operate4WithContext(ctx, highestSplice[0], closings, highestSplice[1], lowest, func(high, closing, high2, low T) T {
		// A flat window has no range, so fall back to the neutral midpoint of -50.
		return helper.SafeDivide(high-closing, high2-low, T(0.5)) * -100
	})
}

// IdlePeriod is the initial period that Williams R won't yield any results.
func (w *WilliamsR[T]) IdlePeriod() int {
	return max(w.Max.IdlePeriod(), w.Min.IdlePeriod())
}

// String is the string representation of the Williams R.
func (w *WilliamsR[T]) String() string {
	return fmt.Sprintf("WILLIAMSR(%d)", w.Max.Period)
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (w *WilliamsR[T]) Compute(highs, lows, closings <-chan T) <-chan T {
	return w.ComputeWithContext(context.Background(), highs, lows, closings)
}
