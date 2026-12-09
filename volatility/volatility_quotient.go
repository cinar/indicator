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
	// DefaultVolatilityQuotientPeriod is the default period for the Volatility Quotient (VQ).
	DefaultVolatilityQuotientPeriod = 20
)

// VolatilityQuotient normalizes True Range against the closing price to measure
// trend volatility quality.
//
//	VQ = SMA(TrueRange / Close, n)
type VolatilityQuotient[T helper.Number] struct {
	Period int
}

// NewVolatilityQuotient initializes a new VolatilityQuotient instance with the default period.
func NewVolatilityQuotient[T helper.Number]() *VolatilityQuotient[T] {
	return NewVolatilityQuotientWithPeriod[T](DefaultVolatilityQuotientPeriod)
}

// NewVolatilityQuotientWithPeriod initializes a new VolatilityQuotient instance with the given period.
func NewVolatilityQuotientWithPeriod[T helper.Number](period int) *VolatilityQuotient[T] {
	return &VolatilityQuotient[T]{
		Period: period,
	}
}

// ComputeWithContext computes the Volatility Quotient over the specified period, supporting context cancellation.
func (vq *VolatilityQuotient[T]) ComputeWithContext(ctx context.Context, highs, lows, closings <-chan T) <-chan T {
	ratios := make(chan float64)

	dup := helper.DuplicateWithContext(ctx, closings, 2)
	closings1, closings2 := dup[0], dup[1]
	tr := NewTrueRange[T]().ComputeWithContext(ctx, highs, lows, closings1)

	go func() {
		defer close(ratios)

		// TrueRange skips the first value, so advance closings2 by 1 to stay aligned.
		select {
		case <-ctx.Done():
			return
		case _, ok := <-closings2:
			if !ok {
				return
			}
		}

		for {
			var trVal, closeVal T
			var ok bool

			select {
			case <-ctx.Done():
				return
			case trVal, ok = <-tr:
				if !ok {
					return
				}
			}

			select {
			case <-ctx.Done():
				return
			case closeVal, ok = <-closings2:
				if !ok {
					return
				}
			}

			var ratio float64
			if closeVal != 0 {
				ratio = float64(trVal) / float64(closeVal)
			}

			select {
			case <-ctx.Done():
				return
			case ratios <- ratio:
			}
		}
	}()

	sma := trend.NewSmaWithPeriod[float64](vq.Period).ComputeWithContext(ctx, ratios)
	return helper.MapWithContext(ctx, sma, func(v float64) T { return T(v) })
}

// IdlePeriod is the initial period that VolatilityQuotient won't yield any results.
func (vq *VolatilityQuotient[T]) IdlePeriod() int {
	return trend.NewSmaWithPeriod[float64](vq.Period).IdlePeriod() + 1
}

// String returns the string representation of VolatilityQuotient.
func (vq *VolatilityQuotient[T]) String() string {
	return fmt.Sprintf("VQ(%d)", vq.Period)
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (vq *VolatilityQuotient[T]) Compute(highs, lows, closings <-chan T) <-chan T {
	return vq.ComputeWithContext(context.Background(), highs, lows, closings)
}
