package analytics

import (
	"context"
	"fmt"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/models"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

type InfluxStore struct {
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
	queryAPI api.QueryAPI
	bucket   string
	org      string
}

func NewInfluxStore(cfg *config.Config) *InfluxStore {
	client := influxdb2.NewClient(cfg.InfluxURL, cfg.InfluxToken)

	return &InfluxStore{
		client:   client,
		writeAPI: client.WriteAPIBlocking(cfg.InfluxOrg, cfg.InfluxBucket),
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

	return s.writeAPI.WritePoint(context.Background(), p)
}

func (s *InfluxStore) GetURLStats(shortCode string, from, to *time.Time) (*models.URLStats, error) {
	if from == nil {
		thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
		from = &thirtyDaysAgo
	}
	if to == nil {
		now := time.Now()
		to = &now
	}

	totalQuery := fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: %s, stop: %s)
		|> filter(fn: (r) => r._measurement == "redirect" and r.short_code == "%s")
		|> count()
	`, s.bucket, from.Format(time.RFC3339), to.Format(time.RFC3339), shortCode)

	result, err := s.queryAPI.Query(context.Background(), totalQuery)
	if err != nil {
		return nil, err
	}

	var totalClicks int64
	for result.Next() {
		if result.Record().Value() != nil {
			if count, ok := result.Record().Value().(int64); ok {
				totalClicks += count
			}
		}
	}

	uniqueQuery := fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: %s, stop: %s)
		|> filter(fn: (r) => r._measurement == "redirect" and r.short_code == "%s")
		|> group(columns: ["ip"])
		|> count()
		|> group()
		|> count()
	`, s.bucket, from.Format(time.RFC3339), to.Format(time.RFC3339), shortCode)

	uniqueResult, err := s.queryAPI.Query(context.Background(), uniqueQuery)
	if err != nil {
		return nil, err
	}

	var uniqueClicks int64
	for uniqueResult.Next() {
		if uniqueResult.Record().Value() != nil {
			if count, ok := uniqueResult.Record().Value().(int64); ok {
				uniqueClicks = count
			}
		}
	}

	dailyQuery := fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: %s, stop: %s)
		|> filter(fn: (r) => r._measurement == "redirect" and r.short_code == "%s")
		|> aggregateWindow(every: 1d, fn: count, createEmpty: false)
	`, s.bucket, from.Format(time.RFC3339), to.Format(time.RFC3339), shortCode)

	dailyResult, err := s.queryAPI.Query(context.Background(), dailyQuery)
	if err != nil {
		return nil, err
	}

	clicksByDay := make(map[string]int64)
	for dailyResult.Next() {
		if dailyResult.Record().Value() != nil && !dailyResult.Record().Time().IsZero() {
			day := dailyResult.Record().Time().Format("2006-01-02")
			if count, ok := dailyResult.Record().Value().(int64); ok {
				clicksByDay[day] = count
			}
		}
	}

	referersQuery := fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: %s, stop: %s)
		|> filter(fn: (r) => r._measurement == "redirect" and r.short_code == "%s" and r.referer != "")
		|> group(columns: ["referer"])
		|> count()
		|> sort(desc: true)
		|> limit(n: 10)
	`, s.bucket, from.Format(time.RFC3339), to.Format(time.RFC3339), shortCode)

	referersResult, err := s.queryAPI.Query(context.Background(), referersQuery)
	if err != nil {
		return nil, err
	}

	topReferers := make(map[string]int64)
	for referersResult.Next() {
		if referersResult.Record().Value() != nil {
			referer := referersResult.Record().ValueByKey("referer").(string)
			if count, ok := referersResult.Record().Value().(int64); ok {
				topReferers[referer] = count
			}
		}
	}

	return &models.URLStats{
		ShortCode:    shortCode,
		TotalClicks:  totalClicks,
		UniqueClicks: uniqueClicks,
		ClicksByDay:  clicksByDay,
		TopReferers:  topReferers,
		CreatedAt:    *from,
	}, nil
}

func (s *InfluxStore) Close() {
	s.client.Close()
}
