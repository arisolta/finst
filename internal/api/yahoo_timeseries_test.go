package api

import (
	"math"
	"testing"

	"github.com/arisolta/finst/internal/model"
)

func TestParseTimeseriesOperatingRevenueAndEPS(t *testing.T) {
	payload := []byte(`{
		"timeseries": {
			"result": [
				{"meta": {"type": ["annualOperatingRevenue"]}, "annualOperatingRevenue": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 16874000000}},
					{"asOfDate": "2025-12-31", "reportedValue": {"raw": 14675000000}}
				]},
				{"meta": {"type": ["annualNetIncome"]}, "annualNetIncome": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 1133000000}},
					{"asOfDate": "2025-12-31", "reportedValue": {"raw": 72000000}}
				]},
				{"meta": {"type": ["annualOrdinarySharesNumber"]}, "annualOrdinarySharesNumber": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 122601693}},
					{"asOfDate": "2025-12-31", "reportedValue": {"raw": 122620351}}
				]},
				{"meta": {"type": ["trailingOperatingRevenue"]}, "trailingOperatingRevenue": [
					{"asOfDate": "2026-06-30", "reportedValue": {"raw": 14456000000}}
				]},
				{"meta": {"type": ["trailingNetIncome"]}, "trailingNetIncome": [
					{"asOfDate": "2026-06-30", "reportedValue": {"raw": -248000000}}
				]}
			]
		}
	}`)

	sts, err := parseFundamentalsTimeseries("KER.PA", payload)
	if err != nil {
		t.Fatal(err)
	}

	var annual2024, ltm *model.FinancialStatement
	for i := range sts {
		if sts[i].PeriodType == model.PeriodAnnual && sts[i].FiscalYear == 2024 {
			annual2024 = &sts[i]
		}
		if sts[i].PeriodType == "LTM" {
			ltm = &sts[i]
		}
	}
	if annual2024 == nil || ltm == nil {
		t.Fatalf("missing statements: %+v", sts)
	}
	if annual2024.Revenue != 16874000000 {
		t.Fatalf("operating revenue not mapped, got %v", annual2024.Revenue)
	}
	wantEPS := 1133000000 / 122601693.0
	if math.Abs(annual2024.AdjEPS-wantEPS) > 0.01 {
		t.Fatalf("eps = %v, want %v", annual2024.AdjEPS, wantEPS)
	}
	if ltm.Revenue != 14456000000 {
		t.Fatalf("ltm revenue = %v", ltm.Revenue)
	}
	if ltm.DilutedShares != 122620351 {
		t.Fatalf("ltm shares not backfilled, got %v", ltm.DilutedShares)
	}
	if math.Abs(ltm.AdjEPS-(-248000000/122620351.0)) > 0.01 {
		t.Fatalf("ltm eps = %v", ltm.AdjEPS)
	}
}

func TestTotalRevenueWinsOverOperatingRevenue(t *testing.T) {
	payload := []byte(`{
		"timeseries": {
			"result": [
				{"meta": {"type": ["annualOperatingRevenue"]}, "annualOperatingRevenue": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 100}}
				]},
				{"meta": {"type": ["annualTotalRevenue"]}, "annualTotalRevenue": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 120}}
				]}
			]
		}
	}`)
	sts, err := parseFundamentalsTimeseries("TEST", payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(sts) != 1 || sts[0].Revenue != 120 {
		t.Fatalf("total revenue should win, got %+v", sts)
	}

	payload = []byte(`{
		"timeseries": {
			"result": [
				{"meta": {"type": ["annualTotalRevenue"]}, "annualTotalRevenue": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 120}}
				]},
				{"meta": {"type": ["annualOperatingRevenue"]}, "annualOperatingRevenue": [
					{"asOfDate": "2024-12-31", "reportedValue": {"raw": 100}}
				]}
			]
		}
	}`)
	sts, err = parseFundamentalsTimeseries("TEST", payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(sts) != 1 || sts[0].Revenue != 120 {
		t.Fatalf("operating revenue overwrote total, got %+v", sts)
	}
}

func TestEnrichRevenueFromQuoteSummary(t *testing.T) {
	primary := []model.FinancialStatement{{
		PeriodType:    model.PeriodAnnual,
		FiscalYear:    2024,
		FiscalPeriod:  model.FiscalPeriodFY,
		PeriodEndDate: "2024-12-31",
		Revenue:       16874000000,
	}}
	fallback := []model.FinancialStatement{{
		PeriodType:    model.PeriodAnnual,
		FiscalYear:    2024,
		FiscalPeriod:  model.FiscalPeriodFY,
		PeriodEndDate: "2024-12-31",
		Revenue:       17194000000,
	}}
	EnrichRevenueFromFallback(primary, fallback)
	if primary[0].Revenue != 17194000000 {
		t.Fatalf("expected quote-summary total revenue, got %v", primary[0].Revenue)
	}

	primary[0].Revenue = 100
	fallback[0].Revenue = 200
	EnrichRevenueFromFallback(primary, fallback)
	if primary[0].Revenue != 100 {
		t.Fatalf("large gap should keep timeseries revenue, got %v", primary[0].Revenue)
	}
}
