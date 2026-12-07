package garmin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// WellnessService exposes daily summaries, stress, steps, hydration, Body Battery, HR, and SpO2.
type WellnessService struct {
	client *Client
}

// DailySummary retrieves the core daily summary for a single calendar date.
// GET /usersummary-service/usersummary/daily
func (s *WellnessService) DailySummary(ctx context.Context, date Date) (DailySummary, error) {
	q := url.Values{}
	q.Set("calendarDate", date.String())
	body, err := s.client.doBytes(ctx, "/usersummary-service/usersummary/daily", q)
	if err != nil {
		return DailySummary{}, err
	}
	return unmarshalObject(body, func(d *DailySummary, raw json.RawMessage) { d.Raw = raw })
}

// DailySummariesV2 retrieves extended daily summary rollups across [start, end].
// GET /usersummary-service/v2/dailysummaries
func (s *WellnessService) DailySummariesV2(ctx context.Context, start, end Date) (DailySummariesV2Response, error) {
	q := url.Values{}
	q.Set("startDate", start.String())
	q.Set("endDate", end.String())
	body, err := s.client.doBytes(ctx, "/usersummary-service/v2/dailysummaries", q)
	if err != nil {
		return DailySummariesV2Response{}, err
	}
	if isEmptyJSON(body) {
		return DailySummariesV2Response{}, nil
	}

	res := DailySummariesV2Response{Raw: json.RawMessage(body)}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		items, err := unmarshalSlice(body, func(d *DailySummaryV2, raw json.RawMessage) { d.Raw = raw })
		if err != nil {
			return DailySummariesV2Response{}, err
		}
		res.Data = items
		return res, nil
	}

	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return DailySummariesV2Response{}, err
	}
	res.Data = make([]DailySummaryV2, len(envelope.Data))
	for i, raw := range envelope.Data {
		if err := json.Unmarshal(raw, &res.Data[i]); err != nil {
			return DailySummariesV2Response{}, err
		}
		res.Data[i].Raw = raw
	}
	return res, nil
}

// StepsRange retrieves daily step statistics across [start, end].
// GET /usersummary-service/stats/steps/daily/{startDate}/{endDate}
func (s *WellnessService) StepsRange(ctx context.Context, start, end Date) ([]StepsDaily, error) {
	path := fmt.Sprintf("/usersummary-service/stats/steps/daily/%s/%s", start.String(), end.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(d *StepsDaily, raw json.RawMessage) { d.Raw = raw })
}

// StressRange retrieves daily stress statistics across [start, end].
// GET /usersummary-service/stats/stress/daily/{startDate}/{endDate}
func (s *WellnessService) StressRange(ctx context.Context, start, end Date) ([]StressDaily, error) {
	path := fmt.Sprintf("/usersummary-service/stats/stress/daily/%s/%s", start.String(), end.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(d *StressDaily, raw json.RawMessage) { d.Raw = raw })
}

// HydrationRange retrieves daily hydration statistics across [start, end].
// GET /usersummary-service/stats/hydration/daily/{startDate}/{endDate}
func (s *WellnessService) HydrationRange(ctx context.Context, start, end Date) ([]HydrationDaily, error) {
	path := fmt.Sprintf("/usersummary-service/stats/hydration/daily/%s/%s", start.String(), end.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(d *HydrationDaily, raw json.RawMessage) { d.Raw = raw })
}

// BodyBatteryRange retrieves daily Body Battery charge/drain reports across [start, end].
// Pass chunks > 0 to include the optional chunks query parameter.
// GET /wellness-service/wellness/bodyBattery/reports/daily
func (s *WellnessService) BodyBatteryRange(ctx context.Context, start, end Date, chunks int) ([]BodyBatteryReport, error) {
	q := url.Values{}
	q.Set("startDate", start.String())
	q.Set("endDate", end.String())
	if chunks > 0 {
		q.Set("chunks", strconv.Itoa(chunks))
	}
	body, err := s.client.doBytes(ctx, "/wellness-service/wellness/bodyBattery/reports/daily", q)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(b *BodyBatteryReport, raw json.RawMessage) { b.Raw = raw })
}

// DailyHeartRate retrieves continuous heart rate records for a calendar date.
// GET /wellness-service/wellness/dailyHeartRate
func (s *WellnessService) DailyHeartRate(ctx context.Context, date Date) (DailyHeartRate, error) {
	q := url.Values{}
	q.Set("date", date.String())
	body, err := s.client.doBytes(ctx, "/wellness-service/wellness/dailyHeartRate", q)
	if err != nil {
		return DailyHeartRate{}, err
	}
	return unmarshalObject(body, func(h *DailyHeartRate, raw json.RawMessage) { h.Raw = raw })
}

// SpO2Acclimation retrieves pulse oximetry and altitude acclimation data for a calendar date.
// GET /wellness-service/wellness/daily/spo2acclimation/{calendarDate}
func (s *WellnessService) SpO2Acclimation(ctx context.Context, date Date) (SpO2Acclimation, error) {
	path := fmt.Sprintf("/wellness-service/wellness/daily/spo2acclimation/%s", date.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return SpO2Acclimation{}, err
	}
	return unmarshalObject(body, func(sp *SpO2Acclimation, raw json.RawMessage) { sp.Raw = raw })
}
