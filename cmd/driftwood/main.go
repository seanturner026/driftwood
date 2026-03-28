package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/seanturner026/driftwood/internal/market"
	"github.com/urfave/cli/v2"
)

var defaultTickers = []string{"VT", "VXUS", "VTI", "VUG", "VGT", "TILIX"}

func main() {
	app := &cli.App{
		Name:  "driftwood",
		Usage: "find the biggest ETF dips the past fortnight",
		Commands: []*cli.Command{
			{
				Name:      "analyze",
				Usage:     "analyze ETF price changes over the past two weeks",
				ArgsUsage: "[TICKER...]",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "vs-market",
						Aliases: []string{"m"},
						Usage:   "show performance relative to SPY",
					},
				},
				Action: runAnalyze,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func runAnalyze(c *cli.Context) error {
	tickers := c.Args().Slice()
	if len(tickers) == 0 {
		tickers = defaultTickers
	}

	showVsMarket := c.Bool("vs-market")

	fetcher := market.NewYahooFetcher()
	results, err := market.Analyze(fetcher, tickers)
	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}

	printResults(results, showVsMarket)
	return nil
}

func printResults(results []market.ETFResult, showVsMarket bool) {
	header := fmt.Sprintf("%-6s  %8s  %8s  %8s  %8s  %8s  %7s",
		"TICKER", "2W AGO", "NOW", "CHANGE", "52W LOW", "52W HIGH", "52W POS")
	if showVsMarket {
		header += fmt.Sprintf("  %8s", "VS SPY")
	}
	fmt.Println(header)
	fmt.Println(strings.Repeat("-", len(header)))

	for _, r := range results {
		line := fmt.Sprintf("%-6s  %8.2f  %8.2f  %+7.2f%%  %8.2f  %8.2f  %6.1f%%",
			r.Ticker, r.PriceThen, r.PriceNow, r.PercentChange,
			r.Week52Low, r.Week52High, r.Week52Position)
		if showVsMarket {
			line += fmt.Sprintf("  %+7.2f%%", r.VSMarket)
		}
		fmt.Println(line)
	}
}
