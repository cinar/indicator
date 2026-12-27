// Copyright (c) 2021-2026 The Indicator Authors.
// The source code is provided under GNU AGPLv3 License.
// https://github.com/cinar/indicator

package backtest_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cinar/indicator/v2/asset"
	"github.com/cinar/indicator/v2/backtest"
	"github.com/cinar/indicator/v2/examples/trend"
	"github.com/cinar/indicator/v2/helper"
	"github.com/cinar/indicator/v2/strategy"
)

func TestBacktest(t *testing.T) {
	repository := asset.NewFileSystemRepository("testdata/repository")

	outputDir, err := os.MkdirTemp("", "bt")
	if err != nil {
		t.Fatal(err)
	}

	defer helper.RemoveAll(t, outputDir)

	htmlReport := backtest.NewHTMLReport(outputDir)
	bt := backtest.NewBacktest(repository, htmlReport)
	bt.Names = append(bt.Names, "brk-b")
	bt.Strategies = append(bt.Strategies, trend.NewApoStrategy())

	err = bt.Run()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacktestAllAssetsAndStrategies(t *testing.T) {
	repository := asset.NewFileSystemRepository("testdata/repository")

	outputDir, err := os.MkdirTemp("", "backtest")
	if err != nil {
		t.Fatal(err)
	}

	defer helper.RemoveAll(t, outputDir)

	htmlReport := backtest.NewHTMLReport(outputDir)
	bt := backtest.NewBacktest(repository, htmlReport)
	bt.Workers = 16

	err = bt.Run()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacktestAllAssetsAndStrategiesWithDataReport(t *testing.T) {
	repository := asset.NewFileSystemRepository("testdata/repository")

	dataReport := backtest.NewDataReport()
	bt := backtest.NewBacktest(repository, dataReport)
	bt.Workers = 16

	err := bt.Run()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacktestNonExistingAsset(t *testing.T) {
	repository := asset.NewFileSystemRepository("testdata/repository")

	outputDir, err := os.MkdirTemp("", "backtest")
	if err != nil {
		t.Fatal(err)
	}

	defer helper.RemoveAll(t, outputDir)

	htmlReport := backtest.NewHTMLReport(outputDir)
	bt := backtest.NewBacktest(repository, htmlReport)
	bt.Names = append(bt.Names, "non_existing")

	err = bt.Run()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacktestNoStrategies(t *testing.T) {
	repository := asset.NewFileSystemRepository("testdata/repository")

	outputDir, err := os.MkdirTemp("", "backtest")
	if err != nil {
		t.Fatal(err)
	}

	defer helper.RemoveAll(t, outputDir)

	htmlReport := backtest.NewHTMLReport(outputDir)
	bt := backtest.NewBacktest(repository, htmlReport)
	bt.Names = append(bt.Names, "brk-b")

	err = bt.Run()
	if err != nil {
		t.Fatal(err)
	}
}

type errorReport struct {
	backtest.Report
}

func (e *errorReport) Begin([]string, []strategy.Strategy) error {
	return fmt.Errorf("begin error")
}

func TestBacktestBeginError(t *testing.T) {
	repository := asset.NewInMemoryRepository()
	report := &errorReport{}
	bt := backtest.NewBacktest(repository, report)

	err := bt.Run()
	if err == nil {
		t.Fatal("expected error")
	}
}

type assetErrorReport struct {
	backtest.Report
}

func (e *assetErrorReport) Begin([]string, []strategy.Strategy) error { return nil }
func (e *assetErrorReport) AssetBegin(string, []strategy.Strategy) error {
	return fmt.Errorf("asset begin error")
}
func (e *assetErrorReport) End() error { return fmt.Errorf("end error") }

func TestBacktestAssetBeginError(t *testing.T) {
	repository := asset.NewInMemoryRepository()
	snapshots := make(chan *asset.Snapshot, 1)
	snapshots <- &asset.Snapshot{Date: time.Now()}
	close(snapshots)
	repository.Append("TEST", snapshots)

	report := &assetErrorReport{}
	bt := backtest.NewBacktest(repository, report)
	bt.Names = []string{"TEST"}

	err := bt.Run()
	if err == nil {
		t.Fatal("expected error from End()")
	}
}

func TestBacktestLastDaysUsesEachAssetLastDate(t *testing.T) {
	repository := asset.NewInMemoryRepository()
	for name, year := range map[string]int{"A": 2010, "B": 2020} {
		last := time.Date(year, time.January, 8, 0, 0, 0, 0, time.UTC)
		snapshots := []*asset.Snapshot{
			{Date: last.AddDate(0, 0, -4), Close: 10},
			{Date: last.AddDate(0, 0, -3), Close: 20},
			{Date: last, Close: 30},
		}
		if err := repository.Append(name, helper.SliceToChan(snapshots)); err != nil {
			t.Fatal(err)
		}
	}

	report := backtest.NewDataReport()
	bt := backtest.NewBacktest(repository, report)
	bt.LastDays = 3
	if err := bt.Run(); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"A", "B"} {
		results := report.Results[name]
		if len(results) != 1 {
			t.Fatalf("%s: got %d results, want 1", name, len(results))
		}
		if got := len(results[0].Transactions); got != 2 {
			t.Fatalf("%s: got %d transactions, want only the cutoff date and last date", name, got)
		}
	}
}

type missingSnapshotsRepository struct {
	asset.Repository
}

func (missingSnapshotsRepository) LastDate(string) (time.Time, error) {
	return time.Date(2020, time.January, 8, 0, 0, 0, 0, time.UTC), nil
}

func TestBacktestSnapshotsUnavailableAfterLastDate(t *testing.T) {
	// A repository can lose the data between the date lookup and GetSince.
	repository := missingSnapshotsRepository{asset.NewInMemoryRepository()}
	if err := repository.Append("empty", helper.SliceToChan([]*asset.Snapshot{})); err != nil {
		t.Fatal(err)
	}
	report := backtest.NewDataReport()
	bt := backtest.NewBacktest(repository, report)
	bt.Names = []string{"missing", "empty"}

	if err := bt.Run(); err != nil {
		t.Fatal(err)
	}
	if _, ok := report.Results["missing"]; ok {
		t.Fatal("unexpected result for missing asset")
	}
	if results, ok := report.Results["empty"]; !ok || len(results) != 0 {
		t.Fatal("expected an empty report for an asset with no remaining snapshots")
	}
}
