package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/seanturner026/driftwood/internal/market"
	"github.com/urfave/cli/v2"
)

var defaultTickers = []string{"VT", "VXUS", "VTI", "VUG", "VGT", "TILIX"}

var (
	styleHeader = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	styleDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleGain   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	styleLoss   = lipgloss.NewStyle().Foreground(lipgloss.Color("#E06C75"))
	styleTicker = lipgloss.NewStyle().Bold(true)
)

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
	const (
		wTicker = 6
		wPrice  = 8
		wChange = 8
		wRange  = 8
		wPos    = 7
	)

	sep := "  "

	header := styleHeader.Render(fmt.Sprintf("%-*s", wTicker, "TICKER")) + sep +
		styleHeader.Render(fmt.Sprintf("%*s", wPrice, "2W AGO")) + sep +
		styleHeader.Render(fmt.Sprintf("%*s", wPrice, "NOW")) + sep +
		styleHeader.Render(fmt.Sprintf("%*s", wChange, "CHANGE")) + sep +
		styleHeader.Render(fmt.Sprintf("%*s", wRange, "52W LOW")) + sep +
		styleHeader.Render(fmt.Sprintf("%*s", wRange, "52W HIGH")) + sep +
		styleHeader.Render(fmt.Sprintf("%*s", wPos, "52W POS"))
	if showVsMarket {
		header += sep + styleHeader.Render(fmt.Sprintf("%*s", wChange, "VS SPY"))
	}

	plainHeader := fmt.Sprintf("%-*s%s%*s%s%*s%s%*s%s%*s%s%*s%s%*s",
		wTicker, "TICKER", sep,
		wPrice, "2W AGO", sep,
		wPrice, "NOW", sep,
		wChange, "CHANGE", sep,
		wRange, "52W LOW", sep,
		wRange, "52W HIGH", sep,
		wPos, "52W POS")
	if showVsMarket {
		plainHeader += sep + fmt.Sprintf("%*s", wChange, "VS SPY")
	}
	divider := styleDim.Render(strings.Repeat("─", len(plainHeader)))

	fmt.Println(header)
	fmt.Println(divider)

	for _, r := range results {
		changeStr := fmt.Sprintf("%+*.2f%%", wChange-1, r.PercentChange)
		var changeStyled string
		if r.PercentChange >= 0 {
			changeStyled = styleGain.Render(changeStr)
		} else {
			changeStyled = styleLoss.Render(changeStr)
		}

		line := styleTicker.Render(fmt.Sprintf("%-*s", wTicker, r.Ticker)) + sep +
			fmt.Sprintf("%*.2f", wPrice, r.PriceThen) + sep +
			fmt.Sprintf("%*.2f", wPrice, r.PriceNow) + sep +
			changeStyled + sep +
			styleDim.Render(fmt.Sprintf("%*.2f", wRange, r.Week52Low)) + sep +
			styleDim.Render(fmt.Sprintf("%*.2f", wRange, r.Week52High)) + sep +
			fmt.Sprintf("%*.1f%%", wPos-1, r.Week52Position)

		if showVsMarket {
			vsStr := fmt.Sprintf("%+*.2f%%", wChange-1, r.VSMarket)
			if r.VSMarket >= 0 {
				line += sep + styleGain.Render(vsStr)
			} else {
				line += sep + styleLoss.Render(vsStr)
			}
		}

		fmt.Println(line)
	}
}
