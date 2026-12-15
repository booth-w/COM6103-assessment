package lichess

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

type LichessData struct {
	White int `json:"white"`
	Black int `json:"black"`
	Draws int `json:"draws"`

	Moves   []OpeningMove  `json:"moves"`
	History []HistoryEntry `json:"history"`
}

type HistoryEntry struct {
	Month string `json:"month"`
	White int    `json:"white"`
	Black int    `json:"black"`
	Draws int    `json:"draws"`
}

type OpeningMove struct {
	White         int    `json:"white"`
	Black         int    `json:"black"`
	Draws         int    `json:"draws"`
	AverageRating int    `json:"averageRating"`
	San           string `json:"san"`
	Uci           string `json:"uci"`
	Opening       struct {
		Eco  string `json:"eco"`
		Name string `json:"name"`
	} `json:"opening"`
}

var explorerHTTPClient = &http.Client{Timeout: 20 * time.Second}

func GetExplorerData(apiKey, database string, query url.Values) (LichessData, error) {
	if database != "lichess" && database != "masters" {
		return LichessData{}, fmt.Errorf("unsupported opening explorer database %q", database)
	}

	endpoint := url.URL{
		Scheme:   "https",
		Host:     "explorer.lichess.org",
		Path:     "/" + database,
		RawQuery: query.Encode(),
	}

	req, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return LichessData{}, fmt.Errorf("create opening explorer request: %w", err)
	}

	if apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	}

	res, err := explorerHTTPClient.Do(req)
	if err != nil {
		return LichessData{}, fmt.Errorf("request opening explorer: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		body, readErr := io.ReadAll(io.LimitReader(res.Body, 4096))
		if readErr != nil {
			return LichessData{}, fmt.Errorf("opening explorer returned %s (read error: %w)", res.Status, readErr)
		}
		return LichessData{}, fmt.Errorf("opening explorer returned %s: %s", res.Status, body)
	}

	var jsonData LichessData
	if err := json.NewDecoder(res.Body).Decode(&jsonData); err != nil {
		return LichessData{}, fmt.Errorf("decode opening explorer response: %w", err)
	}

	return jsonData, nil
}

// Pretty print the JSON data
func PrettyPrint(data LichessData) {
	prettyData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		slog.Error("Error pretty printing JSON", "error", err)
	}
	fmt.Println(string(prettyData))
}
