// Package market provides ETF price fetching and dip analysis.
package market

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// PriceFetcher retrieves historical closing prices for a ticker symbol.
type PriceFetcher interface {
	FetchPrices(ticker string, from, to time.Time) ([]DailyPrice, error)
}

// DailyPrice holds the closing price for a single trading day.
type DailyPrice struct {
	Date  time.Time
	Close float64
}

// YahooFetcher fetches prices from the Yahoo Finance API.
type YahooFetcher struct {
	client *http.Client
}

// NewYahooFetcher returns a YahooFetcher with a sensible default timeout.
func NewYahooFetcher() *YahooFetcher {
	return &YahooFetcher{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

type yahooResponse struct {
	Chart struct {
		Result []struct {
			Timestamps []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Close []float64 `json:"close"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

// FetchPrices retrieves daily closing prices for ticker between from and to.
func (y *YahooFetcher) FetchPrices(ticker string, from, to time.Time) ([]DailyPrice, error) {
	url := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v8/finance/chart/%s?interval=1d&period1=%d&period2=%d",
		ticker, from.Unix(), to.Unix(),
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("building request for %s: %w", ticker, err)
	}
	// Yahoo Finance rejects requests without a browser-like User-Agent.
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := y.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", ticker, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: unexpected status %d", ticker, resp.StatusCode)
	}

	var yr yahooResponse
	if err := json.NewDecoder(resp.Body).Decode(&yr); err != nil {
		return nil, fmt.Errorf("decoding response for %s: %w", ticker, err)
	}

	if yr.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo error for %s: %s", ticker, yr.Chart.Error.Description)
	}

	if len(yr.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data returned for %s", ticker)
	}

	result := yr.Chart.Result[0]
	timestamps := result.Timestamps
	closes := result.Indicators.Quote[0].Close

	if len(timestamps) == 0 || len(closes) == 0 {
		return nil, fmt.Errorf("empty price series for %s", ticker)
	}

	prices := make([]DailyPrice, 0, len(timestamps))
	for i, ts := range timestamps {
		if i >= len(closes) || closes[i] == 0 {
			continue
		}
		prices = append(prices, DailyPrice{
			Date:  time.Unix(ts, 0).UTC(),
			Close: closes[i],
		})
	}

	return prices, nil
}

// FetchYearRange returns the 52-week high and low closing prices for ticker.
func (y *YahooFetcher) FetchYearRange(ticker string) (low, high float64, err error) {
	now := time.Now().UTC()
	oneYearAgo := now.AddDate(-1, 0, 0)

	prices, err := y.FetchPrices(ticker, oneYearAgo, now)
	if err != nil {
		return 0, 0, fmt.Errorf("fetching year range for %s: %w", ticker, err)
	}
	if len(prices) == 0 {
		return 0, 0, fmt.Errorf("no price data for 52w range of %s", ticker)
	}

	low = prices[0].Close
	high = prices[0].Close
	for _, p := range prices[1:] {
		if p.Close < low {
			low = p.Close
		}
		if p.Close > high {
			high = p.Close
		}
	}

	return low, high, nil
}

// YearRangeFetcher retrieves the 52-week high and low for a ticker.
// YahooFetcher satisfies this interface automatically.
type YearRangeFetcher interface {
	FetchYearRange(ticker string) (low, high float64, err error)
}
