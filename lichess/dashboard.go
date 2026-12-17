package lichess

import (
	"errors"
	"fmt"
	"net/url"
	"sync"
)

type DashboardData struct {
	Lichess        LichessData
	Masters        LichessData
	Blitz          LichessData
	Classical      LichessData
	Bullet         LichessData
	UltraBullet    LichessData
	Rapid          LichessData
	Correspondence LichessData
	RatingHeatmap  *RatingHeatmapData
}

func GetDashboardData(apiKey string) (DashboardData, error) {
	type request struct {
		name     string
		database string
		query    url.Values
	}

	requests := []request{
		{name: "lichess", database: "lichess", query: url.Values{"moves": {"20"}, "history": {"true"}}},
		{name: "masters", database: "masters", query: url.Values{"moves": {"20"}}},
	}

	requests = append(requests,
		request{name: "classical", database: "lichess", query: url.Values{"speeds": {"classical"}, "moves": {"20"}}},
		request{name: "blitz", database: "lichess", query: url.Values{"speeds": {"blitz"}, "moves": {"20"}}},
		request{name: "bullet", database: "lichess", query: url.Values{"speeds": {"bullet"}, "moves": {"20"}}},
		request{name: "rapid", database: "lichess", query: url.Values{"speeds": {"rapid"}, "moves": {"20"}}},
		request{name: "ultraBullet", database: "lichess", query: url.Values{"speeds": {"ultraBullet"}, "moves": {"20"}}},
		request{name: "correspondence", database: "lichess", query: url.Values{"speeds": {"correspondence"}, "moves": {"20"}}},
	)

	results := make([]LichessData, len(requests))
	requestErrors := make([]error, len(requests))
	semaphore := make(chan struct{}, 4)
	var waitGroup sync.WaitGroup

	for i, req := range requests {
		waitGroup.Add(1)
		go func(i int, req request) {
			defer waitGroup.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			data, err := GetExplorerData(apiKey, req.database, req.query)
			if err != nil {
				requestErrors[i] = fmt.Errorf("%s: %w", req.name, err)
				return
			}
			results[i] = data
		}(i, req)
	}
	waitGroup.Wait()

	var failures []error
	for _, err := range requestErrors {
		if err != nil {
			failures = append(failures, err)
		}
	}
	if len(failures) > 0 {
		return DashboardData{}, errors.Join(failures...)
	}

	dataByName := make(map[string]LichessData, len(requests))
	for i, req := range requests {
		dataByName[req.name] = results[i]
	}

	data := DashboardData{
		Lichess:        dataByName["lichess"],
		Masters:        dataByName["masters"],
		Blitz:          dataByName["blitz"],
		Classical:      dataByName["classical"],
		Bullet:         dataByName["bullet"],
		UltraBullet:    dataByName["ultraBullet"],
		Rapid:          dataByName["rapid"],
		Correspondence: dataByName["correspondence"],
	}
	return data, nil
}
