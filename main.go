package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"COM6103-assessment/charts"
	"COM6103-assessment/lichess"
)

var API_KEY string
var PGN_PATH string

func initEnv() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		slog.Error("Error loading .env file", "error", err)
	}
	API_KEY = os.Getenv("LICHESS_API_KEY")
	PGN_PATH = os.Getenv("LICHESS_RATED_PGN")
}

func main() {
	initEnv()
	data, err := lichess.GetDashboardData(API_KEY)
	if err != nil {
		slog.Error("Error loading chess data", "error", err)
		os.Exit(1)
	}
	heatmap, err := lichess.GetRatingHeatmapData(PGN_PATH)
	if err != nil {
		slog.Error("Error loading rating heatmap data", "error", err)
		os.Exit(1)
	}
	data.RatingHeatmap = &heatmap
	slog.Info("Starting chess dashboard",
		"address", ":8080",
	)
	err = charts.RenderAll(data)
	if err != nil {
		slog.Error("Error starting chart server", "error", err)
		os.Exit(1)
	}
}
