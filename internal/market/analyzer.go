package market

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// ETFResult holds the analysis outcome for a single ETF.
type ETFResult struct {
	Ticker        string
	PriceThen     float64
	PriceNow      float64
	PercentChange float64
	// VSMarket is the ETF's change minus SPY's change over the same period.
	// Negative means the ETF underperformed the broad market.
	VSMarket float64
	// Week52Low and Week52High are the 52-week closing price extremes.
	Week52Low  float64
	Week52High float64
	// Week52Position is where the current price sits in the 52w range, 0–100%.
	// 0% means at the low, 100% means at the high.
	Week52Position float64
}

type etfResult struct {
	result ETFResult
	err    error
}

// Fetcher combines price history and 52-week range retrieval.
type Fetcher interface {
	PriceFetcher
	YearRangeFetcher
}

// Analyze fetches prices for each ticker and SPY concurrently over the past two
// weeks, returning results sorted from largest drop to largest gain.
func Analyze(fetcher Fetcher, tickers []string) ([]ETFResult, error) {
	now := time.Now().UTC()
	twoWeeksAgo := now.AddDate(0, 0, -14)

	// Fetch SPY benchmark and all tickers concurrently.
	type spyResult struct {
		change float64
		err    error
	}
	spyCh := make(chan spyResult, 1)
	go func() {
		change, err := twoWeekChange(fetcher, "SPY", twoWeeksAgo, now)
		spyCh <- spyResult{change: change, err: err}
	}()

	ch := make(chan etfResult, len(tickers))
	var wg sync.WaitGroup
	for _, ticker := range tickers {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			ch <- analyzeTicker(fetcher, t, twoWeeksAgo, now)
		}(ticker)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	spy := <-spyCh
	if spy.err != nil {
		return nil, fmt.Errorf("fetching SPY benchmark: %w", spy.err)
	}

	results := make([]ETFResult, 0, len(tickers))
	for r := range ch {
		if r.err != nil {
			return nil, r.err
		}
		r.result.VSMarket = r.result.PercentChange - spy.change
		results = append(results, r.result)
	}

	// Sort by percent change ascending so the biggest dips come first.
	sort.Slice(results, func(i, j int) bool {
		return results[i].PercentChange < results[j].PercentChange
	})

	return results, nil
}

func analyzeTicker(fetcher Fetcher, ticker string, from, to time.Time) etfResult {
	prices, err := fetcher.FetchPrices(ticker, from, to)
	if err != nil {
		return etfResult{err: fmt.Errorf("analyzing %s: %w", ticker, err)}
	}
	if len(prices) < 2 {
		return etfResult{err: fmt.Errorf("not enough price data for %s (got %d points)", ticker, len(prices))}
	}

	priceThen := prices[0].Close
	priceNow := prices[len(prices)-1].Close
	pct := (priceNow - priceThen) / priceThen * 100

	low, high, err := fetcher.FetchYearRange(ticker)
	if err != nil {
		return etfResult{err: fmt.Errorf("fetching 52w range for %s: %w", ticker, err)}
	}

	var position float64
	if high > low {
		position = (priceNow - low) / (high - low) * 100
	}

	return etfResult{result: ETFResult{
		Ticker:         ticker,
		PriceThen:      priceThen,
		PriceNow:       priceNow,
		PercentChange:  pct,
		Week52Low:      low,
		Week52High:     high,
		Week52Position: position,
	}}
}

func twoWeekChange(fetcher PriceFetcher, ticker string, from, to time.Time) (float64, error) {
	prices, err := fetcher.FetchPrices(ticker, from, to)
	if err != nil {
		return 0, err
	}
	if len(prices) < 2 {
		return 0, fmt.Errorf("not enough data for %s", ticker)
	}
	pct := (prices[len(prices)-1].Close - prices[0].Close) / prices[0].Close * 100
	return pct, nil
}
