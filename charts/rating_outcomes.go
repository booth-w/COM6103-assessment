package charts

import (
	"fmt"
	"math"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"

	"COM6103-assessment/lichess"
)

const minimumRatingCellGames = 30

func generateRatingOutcomeHeatmap(data lichess.RatingHeatmapData) *charts.HeatMap {
	minBucket, maxBucket := ratingBucketBounds(data)
	labels := make([]string, maxBucket-minBucket+1)
	for i := range labels {
		start := (minBucket + i) * lichess.RatingBucketWidth
		labels[i] = fmt.Sprintf("%d-%d", start, start+lichess.RatingBucketWidth-1)
	}

	var cells []opts.HeatMapData
	for pair, cell := range data.Cells {
		if cell.Games < minimumRatingCellGames {
			continue
		}
		whiteWinRate := float64(cell.WhiteWins) / float64(cell.Games) * 100
		cells = append(cells, opts.HeatMapData{
			Name: fmt.Sprintf("White Elo %s, Black Elo %s",
				ratingBucketLabel(pair.White), ratingBucketLabel(pair.Black)),
			Value: []any{
				pair.Black - minBucket,
				pair.White - minBucket,
				whiteWinRate,
				cell.Games,
			},
		})
	}

	heatmap := charts.NewHeatMap()
	heatmap.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{Width: chartWidth, Height: chartHeight}),
		charts.WithTitleOpts(opts.Title{
			Title: "White win rate by opponent Elo",
			Subtitle: fmt.Sprintf("%s | white wins / all games; draws count as non-wins; cells require n≥%d, blank = insufficient data",
				ratingHeatmapSummary(data), minimumRatingCellGames),
			Left: "center",
			Top:  "10px",
		}),
		charts.WithGridOpts(opts.Grid{Top: "80px", Bottom: "105px", Left: "90px", Right: "35px", ContainLabel: opts.Bool(true)}),
		charts.WithTooltipOpts(opts.Tooltip{Trigger: "item"}),
		charts.WithXAxisOpts(opts.XAxis{
			Type:         "category",
			Data:         labels,
			Name:         "Black Elo (20-point buckets)",
			NameLocation: "middle",
			NameGap:      55,
			AxisLabel:    &opts.AxisLabel{Rotate: 35, FontSize: 9, HideOverlap: opts.Bool(true)},
		}),
		charts.WithYAxisOpts(opts.YAxis{
			Type:         "category",
			Data:         labels,
			Name:         "White Elo (20-point buckets)",
			NameLocation: "middle",
			NameGap:      65,
			AxisLabel:    &opts.AxisLabel{FontSize: 9, HideOverlap: opts.Bool(true)},
		}),
		charts.WithVisualMapOpts(opts.VisualMap{
			Min:        0,
			Max:        100,
			Dimension:  "2",
			Calculable: opts.Bool(false),
			Orient:     "horizontal",
			Left:       "center",
			Bottom:     "5px",
			Text:       []string{"100% White wins", "0% White wins"},
			InRange: &opts.VisualMapInRange{
				Color: []string{"#ff0000", "#ffff66", "#009933"},
			},
		}),
	)
	heatmap.AddSeries("White win rate", cells)
	return heatmap
}

func generateRatingGameCountHeatmap(data lichess.RatingHeatmapData) *charts.HeatMap {
	minBucket, maxBucket := ratingBucketBounds(data)
	labels := make([]string, maxBucket-minBucket+1)
	for i := range labels {
		start := (minBucket + i) * lichess.RatingBucketWidth
		labels[i] = fmt.Sprintf("%d-%d", start, start+lichess.RatingBucketWidth-1)
	}

	maxGames := 0
	var cells []opts.HeatMapData
	for pair, cell := range data.Cells {
		if cell.Games > maxGames {
			maxGames = cell.Games
		}
		cells = append(cells, opts.HeatMapData{
			Name: fmt.Sprintf("White Elo %s, Black Elo %s",
				ratingBucketLabel(pair.White), ratingBucketLabel(pair.Black)),
			Value: []any{
				pair.Black - minBucket,
				pair.White - minBucket,
				cell.Games,
			},
		})
	}
	if maxGames == 0 {
		maxGames = 1
	}

	heatmap := charts.NewHeatMap()
	heatmap.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{Width: chartWidth, Height: chartHeight}),
		charts.WithTitleOpts(opts.Title{
			Title:    "Number of games by Elo pairing",
			Subtitle: fmt.Sprintf("%s | game count in each 20-point Elo pairing", ratingHeatmapSummary(data)),
			Left:     "center",
			Top:      "10px",
		}),
		charts.WithGridOpts(opts.Grid{Top: "80px", Bottom: "105px", Left: "90px", Right: "35px", ContainLabel: opts.Bool(true)}),
		charts.WithTooltipOpts(opts.Tooltip{Trigger: "item"}),
		charts.WithXAxisOpts(opts.XAxis{
			Type:         "category",
			Data:         labels,
			Name:         "Black Elo (20-point buckets)",
			NameLocation: "middle",
			NameGap:      55,
			AxisLabel:    &opts.AxisLabel{Rotate: 35, FontSize: 9, HideOverlap: opts.Bool(true)},
		}),
		charts.WithYAxisOpts(opts.YAxis{
			Type:         "category",
			Data:         labels,
			Name:         "White Elo (20-point buckets)",
			NameLocation: "middle",
			NameGap:      65,
			AxisLabel:    &opts.AxisLabel{FontSize: 9, HideOverlap: opts.Bool(true)},
		}),
		charts.WithVisualMapOpts(opts.VisualMap{
			Min:        0,
			Max:        float32(maxGames),
			Dimension:  "2",
			Calculable: opts.Bool(false),
			Orient:     "horizontal",
			Left:       "center",
			Bottom:     "5px",
			Text:       []string{"More games", "Fewer games"},
			InRange: &opts.VisualMapInRange{
				Color: []string{"#eff3ff", "#08306b"},
			},
		}),
	)
	heatmap.AddSeries("Games", cells)
	return heatmap
}

func ratingBucketBounds(data lichess.RatingHeatmapData) (int, int) {
	minBucket, maxBucket := math.MaxInt, math.MinInt
	for pair := range data.Cells {
		if pair.White < minBucket {
			minBucket = pair.White
		}
		if pair.Black < minBucket {
			minBucket = pair.Black
		}
		if pair.White > maxBucket {
			maxBucket = pair.White
		}
		if pair.Black > maxBucket {
			maxBucket = pair.Black
		}
	}
	return minBucket, maxBucket
}

func ratingBucketLabel(bucket int) string {
	start := bucket * lichess.RatingBucketWidth
	return fmt.Sprintf("%d-%d", start, start+lichess.RatingBucketWidth-1)
}

func ratingHeatmapSummary(data lichess.RatingHeatmapData) string {
	games := 0
	for _, cell := range data.Cells {
		games += cell.Games
	}
	return fmt.Sprintf("n=%d rated standard games across all time controls from PGN", games)
}
