// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package trend_test

import (
	"testing"

	"github.com/cinar/indicator/v2/asset"
	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/strategy"
	"github.com/cinar/indicator/v2/examples/trend"
)

func TestAroonStrategy(t *testing.T) {
	snapshots, err := helper.ReadFromCsvFile[asset.Snapshot]("testdata/brk-b.csv")
	if err != nil {
		t.Fatal(err)
	}

	results, err := helper.ReadFromCsvFile[strategy.Result]("testdata/aroon_strategy.csv")
	if err != nil {
		t.Fatal(err)
	}

	expected := helper.Map(results, func(r *strategy.Result) strategy.Action { return r.Action })

	aroon := trend.NewAroonStrategy()
	actual := aroon.Compute(snapshots)

	err = helper.CheckEquals(actual, expected)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAroonStrategyHold(t *testing.T) {
	snapshots := helper.SliceToChan([]*asset.Snapshot{
		{High: 10, Low: 5},
		{High: 12, Low: 4},
		{High: 11, Low: 6},
		{High: 13, Low: 7},
		{High: 10, Low: 3},
	})
	expected := helper.SliceToChan([]strategy.Action{
		strategy.Hold,
		strategy.Hold,
		strategy.Hold,
		strategy.Buy,
		strategy.Sell,
	})

	aroon := trend.NewAroonStrategy()
	aroon.Aroon.Period = 2

	actual := aroon.Compute(snapshots)

	err := helper.CheckEquals(actual, expected)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAroonStrategyReport(t *testing.T) {
	snapshots, err := helper.ReadFromCsvFile[asset.Snapshot]("testdata/brk-b.csv")
	if err != nil {
		t.Fatal(err)
	}

	aroon := trend.NewAroonStrategy()

	report := aroon.Report(snapshots)

	fileName := "aroon_strategy.html"
	defer helper.Remove(t, fileName)

	err = report.WriteToFile(fileName)
	if err != nil {
		t.Fatal(err)
	}
}
