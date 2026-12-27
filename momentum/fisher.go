// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package momentum

import (
	"fmt"
	"math"

	"context"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/trend"
)

const (
	// DefaultFisherPeriod is the default period for the Fisher Transform.
	DefaultFisherPeriod = 10

	// FisherClamp is the boundary value for clamping.
	FisherClamp = 0.999
)

// Fisher represents the configuration parameters for calculating the
// Fisher Transform. The Fisher Transform is a technical indicator
// that transforms prices into a normal distribution to identify
// price reversals.
//
//	x = 2 * ((close - min) / (max - min)) - 1
//	Fisher = 0.5 * ln((1 + x) / (1 - x))
//
// The clamped x value is bounded between -0.999 and +0.999 to prevent
// division by zero or logarithmic infinity errors.
//
// This is a simplified, non-recursive variant that uses the closing price
// only (rather than the median of high and low) and performs no smoothing
// across iterations. As a result, its output will diverge from the
// canonical Ehlers Fisher Transform implemented by most trading platforms
// (e.g. TradingView, TA-Lib). For the canonical, recursive formula, see
// [EhlersFisher] instead.
//
// Example:
//
//	fisher := momentum.NewFisher[float64]()
//	result := fisher.Compute(closings)
type Fisher[T helper.Float] struct {
	// Period is the lookback period for min/max calculation.
	Period int

	// Max is the Moving Max instance.
	Max *trend.MovingMax[T]

	// Min is the Moving Min instance.
	Min *trend.MovingMin[T]
}

// NewFisher function initializes a new Fisher Transform instance.
func NewFisher[T helper.Float]() *Fisher[T] {
	return &Fisher[T]{
		Period: DefaultFisherPeriod,
		Max:    trend.NewMovingMaxWithPeriod[T](DefaultFisherPeriod),
		Min:    trend.NewMovingMinWithPeriod[T](DefaultFisherPeriod),
	}
}

// ComputeWithContext function takes a channel of numbers and computes the Fisher Transform.
func (f *Fisher[T]) ComputeWithContext(ctx context.Context, closings <-chan T) <-chan T {
	inputs := helper.DuplicateWithContext(ctx, closings, 3)
	input1, input2, input3 := inputs[0], inputs[1], inputs[2]

	// minValues is used twice below (range and close-minus-min), so it
	// needs its own duplicated copy for the second use.
	minSplice := helper.DuplicateWithContext(ctx, f.Min.ComputeWithContext(ctx, input1), 2)
	maxValues := f.Max.ComputeWithContext(ctx, input2)

	// Align close values with min/max outputs
	alignedClosings := helper.SkipWithContext(ctx, input3, f.Period-1)

	// Compute: range = max - min
	rangeValues := helper.SubtractWithContext(ctx, maxValues, minSplice[0])

	// Compute: close - min
	closeMinusMin := helper.SubtractWithContext(ctx, alignedClosings, minSplice[1])

	// Compute: normalized = (close - min) / (max - min). A flat window has
	// no range, so the close counts as the middle of it.
	normalized := helper.OperateWithContext(ctx, closeMinusMin, rangeValues, func(diff, rng T) T {
		return helper.SafeDivide(diff, rng, T(0.5))
	})

	// Compute: x = 2 * normalized - 1
	x := helper.MapWithContext(ctx, normalized, func(v T) T {
		return 2*v - T(1)
	})

	// Clamp x to [-FisherClamp, FisherClamp] and compute Fisher
	result := helper.MapWithContext(ctx, x, func(v T) T {
		fx := float64(v)
		if fx > FisherClamp {
			fx = FisherClamp
		}
		if fx < -FisherClamp {
			fx = -FisherClamp
		}
		return T(0.5 * math.Log((1+fx)/(1-fx)))
	})

	return result
}

// IdlePeriod is the initial period that Fisher Transform won't yield any results.
func (f *Fisher[T]) IdlePeriod() int {
	// Min, Max, and the aligned closings are each independently delayed
	// by Period-1 from the same input, not chained one after another, so
	// the delay doesn't compound.
	return f.Period - 1
}

// String is the string representation of the Fisher Transform.
func (f *Fisher[T]) String() string {
	return fmt.Sprintf("Fisher(%d)", f.Period)
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (f *Fisher[T]) Compute(closings <-chan T) <-chan T {
	return f.ComputeWithContext(context.Background(), closings)
}
