// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package volatility

import (
	"context"
	"fmt"

	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/trend"
)

const (
	// DefaultChandeKrollStopPeriod is the default period (p) for the highest high, lowest low, and ATR.
	DefaultChandeKrollStopPeriod = 10

	// DefaultChandeKrollStopMultiplier is the default ATR multiplier (x).
	DefaultChandeKrollStopMultiplier = 3

	// DefaultChandeKrollStopStopPeriod is the default period (q) used to smooth the preliminary stops.
	DefaultChandeKrollStopStopPeriod = 20
)

// ChandeKrollStop represents the configuration parameters for calculating the Chande Kroll Stop.
// It is a trailing stop indicator, introduced by Tushar Chande and Stanley Kroll in "The New
// Technical Trader", that adapts to market volatility using the ATR and rolling extremes. It is
// calculated in two passes. The first pass creates the preliminary stops from the highest high
// and the lowest low over p periods, offset by x times the ATR over the same p periods. The
// second pass smooths the preliminary stops with their rolling extremes over q periods.
//
//	Preliminary High Stop = Highest High(p) - x * ATR(p)
//	Preliminary Low Stop = Lowest Low(p) + x * ATR(p)
//	Stop Long = Highest(Preliminary High Stop, q)
//	Stop Short = Lowest(Preliminary Low Stop, q)
//
// The defaults are the ones from the book (p=10, x=3, q=20), and the ATR uses SMA as its moving
// average, as in the Atr indicator.
//
// Example:
//
//	cks := volatility.NewChandeKrollStop[float64]()
//	stopLong, stopShort := cks.Compute(highs, lows, closings)
type ChandeKrollStop[T helper.Float] struct {
	// Period is the period (p) for the highest high, lowest low, and ATR.
	Period int

	// Multiplier is the ATR multiplier (x).
	Multiplier T

	// StopPeriod is the period (q) used to smooth the preliminary stops.
	StopPeriod int
}

// NewChandeKrollStop function initializes a new Chande Kroll Stop instance with the default parameters.
func NewChandeKrollStop[T helper.Float]() *ChandeKrollStop[T] {
	return NewChandeKrollStopWithParameters[T](
		DefaultChandeKrollStopPeriod,
		DefaultChandeKrollStopMultiplier,
		DefaultChandeKrollStopStopPeriod,
	)
}

// NewChandeKrollStopWithParameters function initializes a new Chande Kroll Stop instance
// with the given period (p), ATR multiplier (x), and stop period (q).
func NewChandeKrollStopWithParameters[T helper.Float](period int, multiplier T, stopPeriod int) *ChandeKrollStop[T] {
	return &ChandeKrollStop[T]{
		Period:     period,
		Multiplier: multiplier,
		StopPeriod: stopPeriod,
	}
}

// ComputeWithContext function takes channels of highs, lows, and closings, and computes the
// Chande Kroll Stop long and short stops, supporting context cancellation.
func (c *ChandeKrollStop[T]) ComputeWithContext(ctx context.Context, highs, lows, closings <-chan T) (<-chan T, <-chan T) {
	highsSplice := helper.DuplicateWithContext(ctx, highs, 2)
	lowsSplice := helper.DuplicateWithContext(ctx, lows, 2)

	movingMax := trend.NewMovingMaxWithPeriod[T](c.Period)
	movingMin := trend.NewMovingMinWithPeriod[T](c.Period)

	atr := NewAtrWithPeriod[T](c.Period)

	// Align the rolling extremes with the first ATR value.
	maxHighs := helper.SkipWithContext(ctx, movingMax.ComputeWithContext(ctx, highsSplice[0]),
		atr.IdlePeriod()-movingMax.IdlePeriod(),
	)

	minLows := helper.SkipWithContext(ctx, movingMin.ComputeWithContext(ctx, lowsSplice[0]),
		atr.IdlePeriod()-movingMin.IdlePeriod(),
	)

	atrSplice := helper.DuplicateWithContext(ctx,
		helper.MultiplyByWithContext(ctx, atr.ComputeWithContext(ctx, highsSplice[1], lowsSplice[1], closings), c.Multiplier),
		2,
	)

	// First pass: the preliminary high and low stops.
	highStops := helper.SubtractWithContext(ctx, maxHighs, atrSplice[0])
	lowStops := helper.AddWithContext(ctx, minLows, atrSplice[1])

	// Second pass: smooth the preliminary stops with their rolling extremes.
	stopLong := trend.NewMovingMaxWithPeriod[T](c.StopPeriod).ComputeWithContext(ctx, highStops)
	stopShort := trend.NewMovingMinWithPeriod[T](c.StopPeriod).ComputeWithContext(ctx, lowStops)

	return stopLong, stopShort
}

// IdlePeriod is the initial period that Chande Kroll Stop won't yield any results.
func (c *ChandeKrollStop[T]) IdlePeriod() int {
	// ATR idle period (moving average idle period plus one for the previous closing), plus the stop period minus one.
	return NewAtrWithPeriod[T](c.Period).IdlePeriod() + c.StopPeriod - 1
}

// String is the string representation of the Chande Kroll Stop.
func (c *ChandeKrollStop[T]) String() string {
	return fmt.Sprintf("CKS(%d,%v,%d)", c.Period, c.Multiplier, c.StopPeriod)
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (c *ChandeKrollStop[T]) Compute(highs, lows, closings <-chan T) (<-chan T, <-chan T) {
	return c.ComputeWithContext(context.Background(), highs, lows, closings)
}
