package charts

import (
	"sort"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"

	"COM6103-assessment/lichess"
)

func generateWinRateChart(data lichess.LichessData, database string) *charts.Bar {
	bar := charts.NewBar()

	var sans []string
	var whiteRates []opts.BarData
	var blackRates []opts.BarData
	var drawRates []opts.BarData

	moves := mostPlayedMoves(data)

	for _, move := range moves {
		total := float64(move.White + move.Black + move.Draws)
		if total == 0 {
			continue
		}
		sans = append(sans, move.San)

		whiteRates = append(whiteRates, opts.BarData{
			Value: float64(move.White) / total * 100,
		})

		blackRates = append(blackRates, opts.BarData{
			Value: float64(move.Black) / total * 100,
		})

		drawRates = append(drawRates, opts.BarData{
			Value: float64(move.Draws) / total * 100,
		})
	}

	bar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Width:  chartWidth,
			Height: chartHeight,
		}),
		charts.WithTitleOpts(opts.Title{
			Title:    "Outcome rates by opening move",
			Subtitle: database + " | top 10 moves by games played",
			Left:     "center",
			Top:      "10px",
		}),
		charts.WithLegendOpts(opts.Legend{Top: "76px", Left: "center"}),
		charts.WithGridOpts(opts.Grid{Top: "112px", Bottom: "85", ContainLabel: opts.Bool(true)}),
		charts.WithYAxisOpts(opts.YAxis{Type: "value", Max: 100}),
		charts.WithXAxisOpts(opts.XAxis{
			AxisLabel: &opts.AxisLabel{FontSize: 10, HideOverlap: opts.Bool(true)},
		}),
	)

	bar.SetXAxis(sans)

	bar.AddSeries("White wins", whiteRates,
		charts.WithBarChartOpts(opts.BarChart{
			Stack: "total",
		}),
	)

	bar.AddSeries("Black wins", blackRates,
		charts.WithBarChartOpts(opts.BarChart{
			Stack: "total",
		}),
	)

	bar.AddSeries("Draws", drawRates,
		charts.WithBarChartOpts(opts.BarChart{
			Stack: "total",
		}),
	)

	return bar
}

func generatePopularityChart(data lichess.LichessData, database string) *charts.Bar {
	bar := charts.NewBar()

	var sans []string
	var gameCounts []opts.BarData

	moves := mostPlayedMoves(data)

	for _, move := range moves {
		sans = append(sans, move.San)
		gameCounts = append(gameCounts, opts.BarData{
			Value: move.White + move.Black + move.Draws,
		})
	}

	bar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Width:  chartWidth,
			Height: chartHeight,
		}),
		charts.WithTitleOpts(opts.Title{
			Title:    "Most-played opening moves",
			Subtitle: database + " | top 10 by games played",
			Left:     "center",
			Top:      "10px",
		}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(false)}),
		charts.WithGridOpts(opts.Grid{Bottom: "60", ContainLabel: opts.Bool(true)}),
		charts.WithYAxisOpts(opts.YAxis{Type: "value"}),
		charts.WithXAxisOpts(opts.XAxis{
			AxisLabel: &opts.AxisLabel{FontSize: 10, HideOverlap: opts.Bool(true)},
		}),
	)

	bar.SetXAxis(sans)

	bar.AddSeries("Games played", gameCounts)

	return bar
}

func mostPlayedMoves(data lichess.LichessData) []lichess.OpeningMove {
	moves := append([]lichess.OpeningMove(nil), data.Moves...)
	sort.Slice(moves, func(i, j int) bool {
		totalI := moves[i].White + moves[i].Black + moves[i].Draws
		totalJ := moves[j].White + moves[j].Black + moves[j].Draws
		return totalI > totalJ
	})
	if len(moves) > 10 {
		moves = moves[:10]
	}
	return moves
}
