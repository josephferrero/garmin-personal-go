package garmin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// HealthService exposes biometric, sleep, HRV, weight, and nutrition endpoints.
type HealthService struct {
	client *Client
}

// HeartRateZones retrieves the user's configured heart rate zones.
// GET /biometric-service/heartRateZones/v2
func (s *HealthService) HeartRateZones(ctx context.Context) ([]HeartRateZone, error) {
	body, err := s.client.doBytes(ctx, "/biometric-service/heartRateZones/v2", nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(z *HeartRateZone, raw json.RawMessage) { z.Raw = raw })
}

// FitnessAge retrieves fitness age metrics for a calendar date.
// GET /fitnessage-service/fitnessage/v2/{calendarDate}
func (s *HealthService) FitnessAge(ctx context.Context, date Date) (FitnessAge, error) {
	path := fmt.Sprintf("/fitnessage-service/fitnessage/v2/%s", date.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return FitnessAge{}, err
	}
	return unmarshalObject(body, func(f *FitnessAge, raw json.RawMessage) { f.Raw = raw })
}

// WeightGoals retrieves effective weight goals across [start, end].
// GET /goal-service/goal/user/effective/weightgoal/{startDate}/{endDate}
func (s *HealthService) WeightGoals(ctx context.Context, start, end Date) ([]WeightGoal, error) {
	path := fmt.Sprintf("/goal-service/goal/user/effective/weightgoal/%s/%s", start.String(), end.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(g *WeightGoal, raw json.RawMessage) { g.Raw = raw })
}

// HRV retrieves detailed overnight HRV data for a single calendar date.
// GET /hrv-service/hrv/{calendarDate}
func (s *HealthService) HRV(ctx context.Context, date Date) (HRVDay, error) {
	path := fmt.Sprintf("/hrv-service/hrv/%s", date.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return HRVDay{}, err
	}
	return unmarshalObject(body, func(h *HRVDay, raw json.RawMessage) { h.Raw = raw })
}

// HRVRange retrieves daily HRV summaries across [from, to].
// GET /hrv-service/hrv/daily/{fromDate}/{toDate}
func (s *HealthService) HRVRange(ctx context.Context, from, to Date) (HRVRangeResponse, error) {
	path := fmt.Sprintf("/hrv-service/hrv/daily/%s/%s", from.String(), to.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return HRVRangeResponse{}, err
	}
	var res HRVRangeResponse
	res.Raw = json.RawMessage(body)
	var envelope struct {
		HRVSummaries []json.RawMessage `json:"hrvSummaries"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return HRVRangeResponse{}, err
	}
	res.HRVSummaries = make([]HRVSummary, len(envelope.HRVSummaries))
	for i, raw := range envelope.HRVSummaries {
		if err := json.Unmarshal(raw, &res.HRVSummaries[i]); err != nil {
			return HRVRangeResponse{}, err
		}
		res.HRVSummaries[i].Raw = raw
	}
	return res, nil
}

// MaxMETRange retrieves daily VO2 max / Max MET metrics across [start, end].
// GET /metrics-service/metrics/maxmet/daily/{startDate}/{endDate}
func (s *HealthService) MaxMETRange(ctx context.Context, start, end Date) ([]MaxMETEntry, error) {
	path := fmt.Sprintf("/metrics-service/metrics/maxmet/daily/%s/%s", start.String(), end.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(m *MaxMETEntry, raw json.RawMessage) { m.Raw = raw })
}

// FoodLogs retrieves nutrition and food logs for a calendar date.
// GET /nutrition-service/food/logs/{date}
func (s *HealthService) FoodLogs(ctx context.Context, date Date) (FoodLog, error) {
	path := fmt.Sprintf("/nutrition-service/food/logs/%s", date.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return FoodLog{}, err
	}
	return unmarshalObject(body, func(f *FoodLog, raw json.RawMessage) { f.Raw = raw })
}

// DailySleep retrieves detailed sleep breakdown for a wake date.
// GET /sleep-service/sleep/dailySleep
func (s *HealthService) DailySleep(ctx context.Context, date Date) (DailySleep, error) {
	q := url.Values{}
	q.Set("date", date.String())
	body, err := s.client.doBytes(ctx, "/sleep-service/sleep/dailySleep", q)
	if err != nil {
		return DailySleep{}, err
	}
	return unmarshalObject(body, func(d *DailySleep, raw json.RawMessage) { d.Raw = raw })
}

// SleepSummariesRange retrieves daily sleep summaries across [start, end].
// Garmin typically caps this endpoint at 31 days per request; use SplitDateRange for longer ranges.
// GET /sleep-service/sleep/dailySleepSummariesByDate
func (s *HealthService) SleepSummariesRange(ctx context.Context, start, end Date) ([]SleepSummary, error) {
	q := url.Values{}
	q.Set("startDate", start.String())
	q.Set("endDate", end.String())
	body, err := s.client.doBytes(ctx, "/sleep-service/sleep/dailySleepSummariesByDate", q)
	if err != nil {
		return nil, err
	}
	// Handle direct array or single-object/wrapped responses cleanly.
	trimmed := trimLeadingSpace(body)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		return unmarshalSlice(body, func(ss *SleepSummary, raw json.RawMessage) { ss.Raw = raw })
	}
	if len(trimmed) > 0 && trimmed[0] == '{' {
		one, err := unmarshalObject(body, func(ss *SleepSummary, raw json.RawMessage) { ss.Raw = raw })
		if err != nil {
			return nil, err
		}
		return []SleepSummary{one}, nil
	}
	return nil, nil
}

// WeightAll retrieves all weight log entries across [start, end].
// GET /weight-service/weight/all/{startDate}/{endDate}
func (s *HealthService) WeightAll(ctx context.Context, start, end Date) (WeightRangeResponse, error) {
	path := fmt.Sprintf("/weight-service/weight/all/%s/%s", start.String(), end.String())
	return s.fetchWeight(ctx, path)
}

// WeightRange retrieves filtered weight summaries across [start, end].
// GET /weight-service/weight/range/{startDate}/{endDate}
func (s *HealthService) WeightRange(ctx context.Context, start, end Date) (WeightRangeResponse, error) {
	path := fmt.Sprintf("/weight-service/weight/range/%s/%s", start.String(), end.String())
	return s.fetchWeight(ctx, path)
}

func (s *HealthService) fetchWeight(ctx context.Context, path string) (WeightRangeResponse, error) {
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return WeightRangeResponse{}, err
	}
	return unmarshalObject(body, func(w *WeightRangeResponse, raw json.RawMessage) { w.Raw = raw })
}

func trimLeadingSpace(b []byte) []byte {
	for i, c := range b {
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			return b[i:]
		}
	}
	return nil
}
