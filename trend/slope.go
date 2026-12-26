// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package trend

import (
	"fmt"

	"context"

	"github.com/cinar/indicator/v2/helper"
)

const (
	// DefaultSlopePeriod is the default Slope period.
	DefaultSlopePeriod = 14
)

// Slope represents the configuration parameters for calculating the
// Rate of Change Slope indicator.
//
//	Slope = (Current Price - Price n periods ago) / n
//
// It is the endpoint slope: the two-point slope between the first and the
// last value of the window, so it uses n + 1 values. It is not a
// least-squares regression slope, and its values differ from TA-Lib's
// LINEARREG_SLOPE. For the least-squares slope over n values, see Mls.
//
// Refactored to utilize composition of helper.Change and helper.DivideBy.
type Slope[T helper.Float] struct {
	// Time period.
	Period int
}

// NewSlope function initializes a new Slope instance with the default parameters.
func NewSlope[T helper.Float]() *Slope[T] {
	return NewSlopeWithPeriod[T](DefaultSlopePeriod)
}

// NewSlopeWithPeriod function initializes a new Slope instance with the given parameters.
func NewSlopeWithPeriod[T helper.Float](period int) *Slope[T] {
	if period <= 0 {
		period = DefaultSlopePeriod
	}

	return &Slope[T]{
		Period: period,
	}
}

// ComputeWithContext function takes a channel of numbers and computes the Slope.
func (s *Slope[T]) ComputeWithContext(ctx context.Context, values <-chan T) <-chan T {
	return helper.DivideByWithContext(ctx, helper.ChangeWithContext(ctx, values, s.Period), T(s.Period))
}

// IdlePeriod is the initial period that Slope won't yield any results.
func (s *Slope[T]) IdlePeriod() int {
	return s.Period
}

// String is the string representation of the Slope.
func (s *Slope[T]) String() string {
	return fmt.Sprintf("SLOPE(%d)", s.Period)
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (s *Slope[T]) Compute(values <-chan T) <-chan T {
	return s.ComputeWithContext(context.Background(), values)
}
