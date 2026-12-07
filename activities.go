package garmin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
)

// ActivitiesService exposes activity-related Garmin Connect Personal API endpoints.
type ActivitiesService struct {
	client *Client
}

// ActivitySearchParams configures SearchActivities filtering and pagination.
type ActivitySearchParams struct {
	Start           int
	Limit           int
	StartDate       Date
	EndDate         Date
	ActivityType    string
	ActivitySubType string
}

// ActivityTypes returns all supported activity types in simplified form.
// GET /activity-service/activity/activityTypes/simple
func (s *ActivitiesService) ActivityTypes(ctx context.Context) ([]ActivityType, error) {
	body, err := s.client.doBytes(ctx, "/activity-service/activity/activityTypes/simple", nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(t *ActivityType, raw json.RawMessage) { t.Raw = raw })
}

// SearchActivities searches and paginates recorded user activities.
// GET /activitylist-service/activities/search/activities
func (s *ActivitiesService) SearchActivities(ctx context.Context, p ActivitySearchParams) ([]ActivitySummary, error) {
	q := url.Values{}
	if p.Start > 0 {
		q.Set("start", strconv.Itoa(p.Start))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if !p.StartDate.IsZero() {
		q.Set("startDate", p.StartDate.String())
	}
	if !p.EndDate.IsZero() {
		q.Set("endDate", p.EndDate.String())
	}
	if p.ActivityType != "" {
		q.Set("activityType", p.ActivityType)
	}
	if p.ActivitySubType != "" {
		q.Set("activitySubType", p.ActivitySubType)
	}

	body, err := s.client.doBytes(ctx, "/activitylist-service/activities/search/activities", q)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(a *ActivitySummary, raw json.RawMessage) { a.Raw = raw })
}

// Activity retrieves detailed metrics for a single activity.
// GET /activity-service/activity/{activityId}
func (s *ActivitiesService) Activity(ctx context.Context, activityID int64) (ActivityDetail, error) {
	path := fmt.Sprintf("/activity-service/activity/%d", activityID)
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return ActivityDetail{}, err
	}
	return unmarshalObject(body, func(a *ActivityDetail, raw json.RawMessage) { a.Raw = raw })
}

// ActivityWorkouts retrieves structured workouts linked to an activity.
// GET /activity-service/activity/{activityId}/workouts
func (s *ActivitiesService) ActivityWorkouts(ctx context.Context, activityID int64) ([]ActivityWorkout, error) {
	path := fmt.Sprintf("/activity-service/activity/%d/workouts", activityID)
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(w *ActivityWorkout, raw json.RawMessage) { w.Raw = raw })
}

// DownloadActivity downloads the raw activity archive (typically a ZIP containing a .fit file).
// The caller is responsible for closing the returned io.ReadCloser.
// GET /download-service/files/activity/{activityId}
func (s *ActivitiesService) DownloadActivity(ctx context.Context, activityID int64) (io.ReadCloser, error) {
	path := fmt.Sprintf("/download-service/files/activity/%d", activityID)
	return s.client.doRaw(ctx, path, nil)
}

// WellnessActivitySummaryRange retrieves wellness activity summaries across [from, until].
// GET /wellnessactivity-service/activity/summary/range/{fromDate}/{untilDate}
func (s *ActivitiesService) WellnessActivitySummaryRange(ctx context.Context, from, until Date) ([]WellnessActivitySummary, error) {
	path := fmt.Sprintf("/wellnessactivity-service/activity/summary/range/%s/%s", from.String(), until.String())
	body, err := s.client.doBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return unmarshalSlice(body, func(w *WellnessActivitySummary, raw json.RawMessage) { w.Raw = raw })
}
