package charts

import (
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"

	"COM6103-assessment/lichess"
)

func generateHistoryChart(history []lichess.HistoryEntry) *charts.Line {
	line := charts.NewLine()
	var labels []string
	var monthlyGames []opts.LineData
	for _, entry := range history {
		labels = append(labels, entry.Month)
		monthlyGames = append(monthlyGames, opts.LineData{
			Value: entry.White + entry.Black + entry.Draws,
		})
	}

	line.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{Width: chartWidth, Height: chartHeight}),
		charts.WithTitleOpts(opts.Title{
			Title:    "Lichess opening activity over time",
			Subtitle: "Monthly games in the opening explorer database",
			Left:     "center",
			Top:      "10px",
		}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(false)}),
		charts.WithGridOpts(opts.Grid{Top: "80px", Bottom: "75", ContainLabel: opts.Bool(true)}),
		charts.WithYAxisOpts(opts.YAxis{Type: "value", Name: "Games"}),
		charts.WithXAxisOpts(opts.XAxis{
			Type:      "category",
			AxisLabel: &opts.AxisLabel{Rotate: 35, FontSize: 9},
		}),
	)
	line.SetXAxis(labels)
	line.AddSeries("Games", monthlyGames, charts.WithLineChartOpts(opts.LineChart{Smooth: opts.Bool(true)}))
	return line
}
