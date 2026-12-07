package garmin

import (
	"context"
	"encoding/json"
	"fmt"
)

// WomensHealthService exposes menstrual cycle endpoints.
type WomensHealthService struct {
	client *Client
}

// MenstrualCycleSummary retrieves menstrual cycle summary logs for a calendar date.
// GET /periodichealth-service/menstrualcycle/summary/{calendarDate}
func (s *WomensHealthService) MenstrualCycleSummary(ctx context.Context, date Date) (MenstrualCycleSummary, error) {
	path := fmt.Sprintf("/periodichealth-service/menstrualcycle/summary/%s", date.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return MenstrualCycleSummary{}, err
	}
	return unmarshalObject(body, func(m *MenstrualCycleSummary, raw json.RawMessage) { m.Raw = raw })
}

// MenstrualCycleDayView retrieves detailed menstrual cycle day view data for a calendar date.
// GET /periodichealth-service/menstrualcycle/dayview/{calendarDate}
func (s *WomensHealthService) MenstrualCycleDayView(ctx context.Context, date Date) (MenstrualCycleDayView, error) {
	path := fmt.Sprintf("/periodichealth-service/menstrualcycle/dayview/%s", date.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return MenstrualCycleDayView{}, err
	}
	return unmarshalObject(body, func(m *MenstrualCycleDayView, raw json.RawMessage) { m.Raw = raw })
}
