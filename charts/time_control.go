package charts

import (
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"

	"COM6103-assessment/lichess"
)

func generateTimeControlChart(
	all, ultraBullet, bullet, blitz, rapid, classical, correspondence lichess.LichessData,
) *charts.Bar {
	lichessTotal := gameCount(all)

	bar := charts.NewBar()
	bar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{Width: chartWidth, Height: chartHeight}),
		charts.WithTitleOpts(opts.Title{
			Title:    "Lichess time-control share",
			Subtitle: "Share of games by format | all Lichess speed categories",
			Left:     "center",
			Top:      "10px",
		}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(false)}),
		charts.WithGridOpts(opts.Grid{Top: "80px", Bottom: "75", ContainLabel: opts.Bool(true)}),
		charts.WithYAxisOpts(opts.YAxis{Type: "value", Max: 50, Name: "Games (%)"}),
		charts.WithXAxisOpts(opts.XAxis{AxisLabel: &opts.AxisLabel{
			FontSize: 10,
		}}),
	)
	bar.SetXAxis([]string{"Classical", "Blitz", "Bullet", "Rapid", "UltraBullet", "Correspondence"})
	bar.AddSeries("Lichess", []opts.BarData{
		{Value: percentage(gameCount(classical), lichessTotal)},
		{Value: percentage(gameCount(blitz), lichessTotal)},
		{Value: percentage(gameCount(bullet), lichessTotal)},
		{Value: percentage(gameCount(rapid), lichessTotal)},
		{Value: percentage(gameCount(ultraBullet), lichessTotal)},
		{Value: percentage(gameCount(correspondence), lichessTotal)},
	})
	return bar
}
