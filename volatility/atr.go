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
	// DefaultAtrPeriod is the default period for the Average True Range (ATR).
	DefaultAtrPeriod = 14
)

// Atr represents the configuration parameters for calculating the Average True Range (ATR).
// It is a technical analysis indicator that measures market volatility by decomposing the
// entire range of stock prices for that period.
//
//	TR = Max((High - Low), (High - Previous Closing), (Previous Closing - Low))
//	ATR = MA TR
//
// By default, Wilder's smoothing (RMA) is used as the MA, as in Wilder's original definition.
//
// Example:
//
//	atr := volatility.NewAtr()
//	atr.Compute(highs, lows, closings)
type Atr[T helper.Float] struct {
	// Ma is the moving average for the ATR.
	Ma trend.Ma[T]
}

// NewAtr function initializes a new ATR instance with the default parameters.
func NewAtr[T helper.Float]() *Atr[T] {
	return NewAtrWithPeriod[T](DefaultAtrPeriod)
}

// NewAtrWithPeriod function initializes a new ATR instance with the given period.
func NewAtrWithPeriod[T helper.Float](period int) *Atr[T] {
	return NewAtrWithMa(trend.NewRmaWithPeriod[T](period))
}

// NewAtrWithMa function initializes a new ATR instance with the given moving average instance.
func NewAtrWithMa[T helper.Float](ma trend.Ma[T]) *Atr[T] {
	return &Atr[T]{
		Ma: ma,
	}
}

// ComputeWithContext function takes a channel of numbers and computes the ATR over the specified period, supporting context cancellation.
func (a *Atr[T]) ComputeWithContext(ctx context.Context, highs, lows, closings <-chan T) <-chan T {
	tr := NewTrueRange[T]().ComputeWithContext(ctx, highs, lows, closings)

	atr := trend.ComputeMaWithContext(ctx, a.Ma, tr)

	return atr
}

// IdlePeriod is the initial period that ATR won't yield any results.
func (a *Atr[T]) IdlePeriod() int {
	// Ma idle period and for using the previous closing.
	return a.Ma.IdlePeriod() + 1
}

// String is the string representation of the ATR.
func (a *Atr[T]) String() string {
	return fmt.Sprintf("ATR(%s)", a.Ma.String())
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (a *Atr[T]) Compute(highs, lows, closings <-chan T) <-chan T {
	return a.ComputeWithContext(context.Background(), highs, lows, closings)
}
