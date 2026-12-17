package lichess

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	RatingBucketWidth      = 20
	maxSupportedRating     = 4000
	ratingHeatmapCacheFile = "lichess_rating_heatmap_cache.json"
)

var pgnTagPattern = regexp.MustCompile(`^\[([A-Za-z0-9_]+)\s+"((?:\\.|[^"\\])*)"\]\s*$`)

type RatingHeatmapData struct {
	Cells map[RatingBucketPair]RatingHeatmapCell
}

type RatingBucketPair struct {
	White int
	Black int
}

type RatingHeatmapCell struct {
	Games     int
	WhiteWins int
}

type ratingHeatmapCache struct {
	Cells []ratingHeatmapEntry `json:"cells"`
}

type ratingHeatmapEntry struct {
	WhiteBucket int `json:"whiteBucket"`
	BlackBucket int `json:"blackBucket"`
	Games       int `json:"games"`
	WhiteWins   int `json:"whiteWins"`
}

type ratingPGNHeader struct {
	event    string
	variant  string
	result   string
	whiteElo string
	blackElo string
	hasEvent bool
}

func GetRatingHeatmapData(pgnPath string) (RatingHeatmapData, error) {
	data, err := readRatingHeatmapCache(ratingHeatmapCacheFile)
	if err == nil {
		slog.Info("Rating heatmap cache loaded",
			"file", ratingHeatmapCacheFile,
			"cells", len(data.Cells),
		)
		return data, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return RatingHeatmapData{}, err
	}
	if strings.TrimSpace(pgnPath) == "" {
		return RatingHeatmapData{}, fmt.Errorf("set LICHESS_RATED_PGN to a rated-games PGN file; no heatmap cache exists")
	}

	data, err = parseRatingPGN(pgnPath)
	if err != nil {
		return RatingHeatmapData{}, err
	}
	if err := writeRatingHeatmapCache(data); err != nil {
		return RatingHeatmapData{}, err
	}
	slog.Info("Rating heatmap built from PGN",
		"file", pgnPath,
		"games", ratingHeatmapGameCount(data),
		"cells", len(data.Cells),
	)
	return data, nil
}

func readRatingHeatmapCache(path string) (RatingHeatmapData, error) {
	serialized, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			slog.Info("Rating heatmap cache not found",
				"file", path,
			)
			return RatingHeatmapData{}, os.ErrNotExist
		}
		return RatingHeatmapData{}, fmt.Errorf("read heatmap cache: %w", err)
	}
	var cache ratingHeatmapCache
	if err := json.Unmarshal(serialized, &cache); err != nil {
		return RatingHeatmapData{}, fmt.Errorf("decode heatmap cache: %w; delete %s to rebuild it", err, path)
	}
	if len(cache.Cells) == 0 {
		return RatingHeatmapData{}, fmt.Errorf("heatmap cache contains no cells; delete %s to rebuild it", path)
	}

	data := RatingHeatmapData{Cells: make(map[RatingBucketPair]RatingHeatmapCell, len(cache.Cells))}
	maxBucket := maxSupportedRating / RatingBucketWidth
	for i, entry := range cache.Cells {
		pair := RatingBucketPair{White: entry.WhiteBucket, Black: entry.BlackBucket}
		if pair.White < 0 || pair.Black < 0 || pair.White > maxBucket || pair.Black > maxBucket ||
			entry.Games <= 0 || entry.WhiteWins < 0 || entry.WhiteWins > entry.Games {
			return RatingHeatmapData{}, fmt.Errorf("heatmap cache contains invalid cell %d; delete %s to rebuild it", i, path)
		}
		if _, duplicate := data.Cells[pair]; duplicate {
			return RatingHeatmapData{}, fmt.Errorf("heatmap cache contains a duplicate cell %d; delete %s to rebuild it", i, path)
		}
		data.Cells[pair] = RatingHeatmapCell{Games: entry.Games, WhiteWins: entry.WhiteWins}
	}
	return data, nil
}

func writeRatingHeatmapCache(data RatingHeatmapData) error {
	pairs := make([]RatingBucketPair, 0, len(data.Cells))
	for pair := range data.Cells {
		pairs = append(pairs, pair)
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].White == pairs[j].White {
			return pairs[i].Black < pairs[j].Black
		}
		return pairs[i].White < pairs[j].White
	})
	cache := ratingHeatmapCache{
		Cells: make([]ratingHeatmapEntry, 0, len(pairs)),
	}
	for _, pair := range pairs {
		cell := data.Cells[pair]
		cache.Cells = append(cache.Cells, ratingHeatmapEntry{
			WhiteBucket: pair.White,
			BlackBucket: pair.Black,
			Games:       cell.Games,
			WhiteWins:   cell.WhiteWins,
		})
	}
	serialized, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return fmt.Errorf("encode heatmap cache: %w", err)
	}
	file, err := os.OpenFile(ratingHeatmapCacheFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		_, cacheErr := readRatingHeatmapCache(ratingHeatmapCacheFile)
		return cacheErr
	}
	if err != nil {
		return fmt.Errorf("create heatmap cache: %w", err)
	}
	if _, err := file.Write(serialized); err != nil {
		file.Close()
		os.Remove(ratingHeatmapCacheFile)
		return fmt.Errorf("write heatmap cache: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		os.Remove(ratingHeatmapCacheFile)
		return fmt.Errorf("sync heatmap cache: %w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(ratingHeatmapCacheFile)
		return fmt.Errorf("close heatmap cache: %w", err)
	}
	slog.Info("Rating heatmap cache written",
		"file", ratingHeatmapCacheFile,
		"games", ratingHeatmapGameCount(data),
		"cells", len(data.Cells),
	)
	return nil
}

func parseRatingPGN(path string) (RatingHeatmapData, error) {
	file, err := os.Open(path)
	if err != nil {
		return RatingHeatmapData{}, fmt.Errorf("open rated-games PGN: %w", err)
	}
	defer file.Close()
	slog.Info("Reading rated-games PGN",
		"file", path,
	)

	data := RatingHeatmapData{Cells: make(map[RatingBucketPair]RatingHeatmapCell)}
	header := ratingPGNHeader{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			key, value, ok := parsePGNTag(line)
			if !ok {
				return RatingHeatmapData{}, fmt.Errorf("invalid PGN tag at line %d", lineNumber)
			}
			if key == "Event" && header.hasEvent {
				addPGNGame(&data, header)
				header = ratingPGNHeader{}
			}
			setPGNHeaderTag(&header, key, value)
			continue
		}
		if header.hasEvent {
			addPGNGame(&data, header)
			header = ratingPGNHeader{}
		}
	}
	if err := scanner.Err(); err != nil {
		return RatingHeatmapData{}, fmt.Errorf("read rated-games PGN: %w", err)
	}
	if header.hasEvent {
		addPGNGame(&data, header)
	}
	if len(data.Cells) == 0 {
		return RatingHeatmapData{}, fmt.Errorf("PGN contains no rated standard games with valid Elo ratings and completed results")
	}
	slog.Info("Rated-games PGN processed",
		"games", ratingHeatmapGameCount(data),
		"cells", len(data.Cells),
	)
	return data, nil
}

func parsePGNTag(line string) (string, string, bool) {
	matches := pgnTagPattern.FindStringSubmatch(line)
	if len(matches) != 3 {
		return "", "", false
	}
	value, err := strconv.Unquote(`"` + matches[2] + `"`)
	if err != nil {
		return "", "", false
	}
	return matches[1], value, true
}

func setPGNHeaderTag(header *ratingPGNHeader, key, value string) {
	switch key {
	case "Event":
		header.event = value
		header.hasEvent = true
	case "Variant":
		header.variant = value
	case "Result":
		header.result = value
	case "WhiteElo":
		header.whiteElo = value
	case "BlackElo":
		header.blackElo = value
	}
}

func addPGNGame(data *RatingHeatmapData, header ratingPGNHeader) {
	if !strings.HasPrefix(strings.ToLower(header.event), "rated ") ||
		(header.variant != "" && !strings.EqualFold(header.variant, "standard")) {
		return
	}
	whiteRating, whiteErr := strconv.Atoi(header.whiteElo)
	blackRating, blackErr := strconv.Atoi(header.blackElo)
	if whiteErr != nil || blackErr != nil ||
		whiteRating < 1 || blackRating < 1 ||
		whiteRating > maxSupportedRating || blackRating > maxSupportedRating {
		return
	}
	if header.result != "1-0" && header.result != "1/2-1/2" && header.result != "0-1" {
		return
	}

	pair := RatingBucketPair{
		White: whiteRating / RatingBucketWidth,
		Black: blackRating / RatingBucketWidth,
	}
	cell := data.Cells[pair]
	cell.Games++
	if header.result == "1-0" {
		cell.WhiteWins++
	}
	data.Cells[pair] = cell
}

func ratingHeatmapGameCount(data RatingHeatmapData) int {
	games := 0
	for _, cell := range data.Cells {
		games += cell.Games
	}
	return games
}
