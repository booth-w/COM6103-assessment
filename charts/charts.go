package charts

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"os"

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
	page.AddCustomizedJSAssets("modal.js", "chart-notes.js")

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

	investigation, err := os.ReadFile("charts/investigation.html")
	if err != nil {
		return fmt.Errorf("read investigation content: %w", err)
	}
	references, err := os.ReadFile("charts/references.html")
	if err != nil {
		return fmt.Errorf("read references content: %w", err)
	}
	var renderedPage bytes.Buffer
	if err := page.Render(&renderedPage); err != nil {
		return fmt.Errorf("render dashboard page: %w", err)
	}
	pageHTML, err := insertHTMLBefore(renderedPage.Bytes(), []byte(`<div class="box">`), investigation)
	if err != nil {
		return fmt.Errorf("insert investigation intro: %w", err)
	}
	pageHTML, err = insertHTMLBefore(pageHTML, []byte("</body>"), references)
	if err != nil {
		return fmt.Errorf("insert references: %w", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(pageHTML); err != nil {
			slog.Warn("Failed to write dashboard page", "error", err)
		}
	})

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "charts/style.css")
	})

	http.HandleFunc("/modal.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "charts/modal.js")
	})

	http.HandleFunc("/chart-notes.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "charts/chart-notes.js")
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		return fmt.Errorf("listen on :8080: %w", err)
	}
	return nil
}

func insertHTMLBefore(document, marker, insertion []byte) ([]byte, error) {
	index := bytes.Index(document, marker)
	if index < 0 {
		return nil, fmt.Errorf("HTML marker %q not found", marker)
	}
	result := make([]byte, 0, len(document)+len(insertion))
	result = append(result, document[:index]...)
	result = append(result, insertion...)
	result = append(result, document[index:]...)
	return result, nil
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
