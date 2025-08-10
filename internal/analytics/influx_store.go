package analytics

import (
	"context"
	"fmt"
	"log"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/models"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

type InfluxStoreInterface interface {
	StoreRedirectEvent(event *models.RedirectEvent) error
	GetURLStats(shortCode string, from, to *time.Time) (*models.URLStats, error)
	Close()
}

type InfluxStore struct {
	client   influxdb2.Client
	writeAPI api.WriteAPI
	queryAPI api.QueryAPI
	bucket   string
	org      string
}

func NewInfluxStore(cfg *config.Config) *InfluxStore {
	client := influxdb2.NewClient(cfg.InfluxURL, cfg.InfluxToken)

	writeAPI := client.WriteAPI(cfg.InfluxOrg, cfg.InfluxBucket)
	go func() {
		for err := range writeAPI.Errors() {
			log.Printf("Influx write error: %v", err)
		}
	}()

	return &InfluxStore{
		client:   client,
		writeAPI: writeAPI,
		queryAPI: client.QueryAPI(cfg.InfluxOrg),
		bucket:   cfg.InfluxBucket,
		org:      cfg.InfluxOrg,
	}
}

func (s *InfluxStore) StoreRedirectEvent(event *models.RedirectEvent) error {
	p := influxdb2.NewPoint("redirect",
		map[string]string{
			"short_code": event.ShortCode,
			"user_agent": event.UserAgent,
			"ip":         event.IP,
			"referer":    event.Referer,
		},
		map[string]interface{}{
			"count": 1,
		},
		event.Timestamp)

	s.writeAPI.WritePoint(p)
	return nil
}

func (s *InfluxStore) GetURLStats(shortCode string, from, to *time.Time) (*models.URLStats, error) {
	timeRange := s.normalizeTimeRange(from, to)

	totalClicks, err := s.getTotalClicks(shortCode, timeRange)
	if err != nil {
		return nil, err
	}

	uniqueClicks, err := s.getUniqueClicks(shortCode, timeRange)
	if err != nil {
		return nil, err
	}

	clicksByDay, err := s.getClicksByDay(shortCode, timeRange)
	if err != nil {
		return nil, err
	}

	topReferers, err := s.getTopReferers(shortCode, timeRange)
	if err != nil {
		return nil, err
	}

	topUserAgents, err := s.getTopUserAgents(shortCode, timeRange)
	if err != nil {
		return nil, err
	}

	createdAt, lastClick := s.getTimeStats(shortCode, timeRange)

	return &models.URLStats{
		ShortCode:     shortCode,
		TotalClicks:   totalClicks,
		UniqueClicks:  uniqueClicks,
		ClicksByDay:   clicksByDay,
		TopReferers:   topReferers,
		TopUserAgents: topUserAgents,
		CreatedAt:     createdAt,
		LastClick:     lastClick,
	}, nil
}

type timeRange struct {
	from time.Time
	to   time.Time
}

func (s *InfluxStore) normalizeTimeRange(from, to *time.Time) timeRange {
	var timeFrom, timeTo time.Time

	if from == nil {
		timeFrom = time.Now().AddDate(0, 0, -30)
	} else {
		timeFrom = *from
	}

	if to == nil {
		timeTo = time.Now()
	} else {
		timeTo = *to
	}

	return timeRange{from: timeFrom, to: timeTo}
}

func (s *InfluxStore) buildBaseQuery(shortCode string, tr timeRange) string {
	return fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: %s, stop: %s)
		|> filter(fn: (r) => r._measurement == "redirect" and r.short_code == "%s")`,
		s.bucket, tr.from.Format(time.RFC3339), tr.to.Format(time.RFC3339), shortCode)
}

func (s *InfluxStore) getTotalClicks(shortCode string, tr timeRange) (int64, error) {
	query := s.buildBaseQuery(shortCode, tr) + `|> count()`

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return 0, err
	}

	var total int64
	for result.Next() {
		if count, ok := result.Record().Value().(int64); ok {
			total += count
		}
	}

	return total, nil
}

func (s *InfluxStore) getUniqueClicks(shortCode string, tr timeRange) (int64, error) {
	query := s.buildBaseQuery(shortCode, tr) + `
		|> group(columns: ["ip"])
		|> count()
		|> group()
		|> count()`

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return 0, err
	}

	var unique int64
	for result.Next() {
		if count, ok := result.Record().Value().(int64); ok {
			unique = count
		}
	}

	return unique, nil
}

func (s *InfluxStore) getClicksByDay(shortCode string, tr timeRange) (map[string]int64, error) {
	query := s.buildBaseQuery(shortCode, tr) + `
		|> aggregateWindow(every: 1d, fn: count, createEmpty: false)`

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	clicksByDay := make(map[string]int64)
	for result.Next() {
		if result.Record().Value() != nil {
			day := result.Record().Time().Format("2006-01-02")
			if count, ok := result.Record().Value().(int64); ok {
				clicksByDay[day] = count
			}
		}
	}

	return clicksByDay, nil
}

func (s *InfluxStore) getTopReferers(shortCode string, tr timeRange) (map[string]int64, error) {
	query := s.buildBaseQuery(shortCode, tr) + `
		|> filter(fn: (r) => r.referer != "")
		|> group(columns: ["referer"])
		|> count()
		|> sort(desc: true)
		|> limit(n: 10)`

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	topReferers := make(map[string]int64)
	for result.Next() {
		if result.Record().Value() != nil {
			referer := result.Record().ValueByKey("referer").(string)
			if count, ok := result.Record().Value().(int64); ok {
				topReferers[referer] = count
			}
		}
	}

	return topReferers, nil
}

func (s *InfluxStore) getTopUserAgents(shortCode string, tr timeRange) (map[string]int64, error) {
	query := s.buildBaseQuery(shortCode, tr) + `
		|> filter(fn: (r) => r.user_agent != "")
		|> group(columns: ["user_agent"])
		|> count()
		|> sort(desc: true)
		|> limit(n: 10)`

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	topUserAgents := make(map[string]int64)
	for result.Next() {
		if result.Record().Value() != nil {
			userAgent := result.Record().ValueByKey("user_agent").(string)
			if count, ok := result.Record().Value().(int64); ok {
				topUserAgents[userAgent] = count
			}
		}
	}

	return topUserAgents, nil
}

func (s *InfluxStore) getTimeStats(shortCode string, tr timeRange) (time.Time, *time.Time) {
	firstQuery := s.buildBaseQuery(shortCode, tr) + `
		|> sort(columns: ["_time"])
		|> limit(n: 1)`

	lastQuery := s.buildBaseQuery(shortCode, tr) + `
		|> sort(columns: ["_time"], desc: true)
		|> limit(n: 1)`

	var createdAt time.Time
	var lastClick *time.Time

	if result, err := s.queryAPI.Query(context.Background(), firstQuery); err == nil {
		for result.Next() {
			if result.Record().Time() != (time.Time{}) {
				createdAt = result.Record().Time()
				break
			}
		}
	}

	if result, err := s.queryAPI.Query(context.Background(), lastQuery); err == nil {
		for result.Next() {
			if result.Record().Time() != (time.Time{}) {
				lastClickTime := result.Record().Time()
				lastClick = &lastClickTime
				break
			}
		}
	}

	if createdAt.IsZero() {
		createdAt = tr.from
	}

	return createdAt, lastClick
}

func (s *InfluxStore) Close() {
	s.writeAPI.Flush()
	s.client.Close()
}

func (s *InfluxStore) SetWriteAPI(writeAPI api.WriteAPI) {
	s.writeAPI = writeAPI
}

func (s *InfluxStore) SetQueryAPI(queryAPI api.QueryAPI) {
	s.queryAPI = queryAPI
}
