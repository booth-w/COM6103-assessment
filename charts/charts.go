package charts

import (
	"fmt"
	"net/http"

	"github.com/go-echarts/go-echarts/v2/components"

	"COM6103-assessment/lichess"
)

const (
	chartWidth  = "50vw"
	chartHeight = "50vh"
)

func RenderAll(data lichess.DashboardData) error {
	page := components.NewPage()
	page.SetPageTitle("Chess Opening Insights")
	page.SetLayout(components.PageFlexLayout)
	page.AddCustomizedCSSAssets("style.css")
	page.AddCustomizedJSAssets("modal.js")

	page.AddCharts(
		generatePopularityChart(data.Lichess, "Lichess database"),
		generatePopularityChart(data.Masters, "Masters database"),
		generateWinRateChart(data.Lichess, "Lichess database"),
		generateWinRateChart(data.Masters, "Masters database"),
		generateTimeControlChart(
			data.Lichess,
			data.UltraBullet,
			data.Bullet,
			data.Blitz,
			data.Rapid,
			data.Classical,
			data.Correspondence,
		),
		generateHistoryChart(data.Lichess.History),
	)
	if data.RatingHeatmap != nil {
		page.AddCharts(
			generateRatingOutcomeHeatmap(*data.RatingHeatmap),
			generateRatingGameCountHeatmap(*data.RatingHeatmap),
		)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		page.Render(w)
	})

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "charts/style.css")
	})

	http.HandleFunc("/modal.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "charts/modal.js")
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		return fmt.Errorf("listen on :8080: %w", err)
	}
	return nil
}

func gameCount(data lichess.LichessData) float64 {
	total := data.White + data.Black + data.Draws
	if total == 0 {
		for _, move := range data.Moves {
			total += move.White + move.Black + move.Draws
		}
	}
	return float64(total)
}

func percentage(value, total float64) float64 {
	if total == 0 {
		return 0
	}
	return value / total * 100
}
