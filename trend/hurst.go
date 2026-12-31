// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package trend

import (
	"context"
	"fmt"
	"math"

	"github.com/cinar/indicator/v2/helper"
)

const (
	// DefaultHurstPeriod is the default rolling window size for the Hurst Exponent.
	DefaultHurstPeriod = 100
)

// Hurst computes the rolling Hurst Exponent using Rescaled Range (R/S) analysis
// to measure long-term memory of time series data (H > 0.5 trending, H < 0.5 mean-reverting).
type Hurst[T helper.Float] struct {
	Period int
}

// NewHurst initializes a new Hurst instance with the default period.
func NewHurst[T helper.Float]() *Hurst[T] {
	return NewHurstWithPeriod[T](DefaultHurstPeriod)
}

// NewHurstWithPeriod initializes a new Hurst instance with the given period.
func NewHurstWithPeriod[T helper.Float](period int) *Hurst[T] {
	return &Hurst[T]{
		Period: period,
	}
}

// ComputeWithContext computes the rolling Hurst Exponent over the configured period.
func (h *Hurst[T]) ComputeWithContext(ctx context.Context, closings <-chan T) <-chan T {
	out := make(chan T, cap(closings))

	go func() {
		defer close(out)

		window := make([]float64, 0, h.Period)
		for {
			var v T
			var ok bool

			select {
			case <-ctx.Done():
				return
			case v, ok = <-closings:
				if !ok {
					return
				}
			}

			window = append(window, float64(v))
			if len(window) > h.Period {
				window = window[1:]
			}
			if len(window) < h.Period {
				continue
			}

			hurstVal := computeHurstRS(window)
			select {
			case <-ctx.Done():
				return
			case out <- T(hurstVal):
			}
		}
	}()

	return out
}

// Compute wraps ComputeWithContext for backwards compatibility.
//
// Deprecated: Use ComputeWithContext instead.
func (h *Hurst[T]) Compute(closings <-chan T) <-chan T {
	return h.ComputeWithContext(context.Background(), closings)
}

// IdlePeriod is the initial period that Hurst won't yield any results.
func (h *Hurst[T]) IdlePeriod() int {
	if h.Period <= 1 {
		return 0
	}
	return h.Period - 1
}

// String returns the string representation of Hurst.
func (h *Hurst[T]) String() string {
	return fmt.Sprintf("Hurst(%d)", h.Period)
}

func computeHurstRS(series []float64) float64 {
	n := len(series)
	if n < 8 {
		return 0.5
	}

	var logN, logRS []float64
	for size := 8; size <= n; size *= 2 {
		numChunks := n / size
		if numChunks == 0 {
			continue
		}

		var sumRS float64
		var validChunks int
		for c := 0; c < numChunks; c++ {
			chunk := series[c*size : (c+1)*size]
			rs := rescaledRange(chunk)
			if rs > 0 {
				sumRS += rs
				validChunks++
			}
		}

		if validChunks > 0 {
			logN = append(logN, math.Log(float64(size)))
			logRS = append(logRS, math.Log(sumRS/float64(validChunks)))
		}
	}

	if len(logN) < 2 {
		return 0.5
	}

	return olsSlope(logN, logRS)
}

func rescaledRange(chunk []float64) float64 {
	n := float64(len(chunk))
	var sum float64
	for _, v := range chunk {
		sum += v
	}
	mean := sum / n

	var cumDev, minDev, maxDev, sumSq float64
	for i, v := range chunk {
		diff := v - mean
		sumSq += diff * diff
		cumDev += diff
		if i == 0 || cumDev < minDev {
			minDev = cumDev
		}
		if i == 0 || cumDev > maxDev {
			maxDev = cumDev
		}
	}

	stdDev := math.Sqrt(sumSq / n)
	if stdDev == 0 {
		return 0
	}
	return (maxDev - minDev) / stdDev
}

func olsSlope(x, y []float64) float64 {
	n := float64(len(x))
	var sumX, sumY, sumXY, sumXX float64
	for i := range x {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumXX += x[i] * x[i]
	}
	denom := n*sumXX - sumX*sumX
	if denom == 0 {
		return 0.5
	}
	return (n*sumXY - sumX*sumY) / denom
}
