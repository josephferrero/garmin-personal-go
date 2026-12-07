package garmin_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/josephferrero/garmin-personal-go"
)

func makeTestJWT(exp time.Time) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadJSON, _ := json.Marshal(map[string]any{"exp": exp.Unix(), "sub": "test"})
	payload := base64.RawURLEncoding.EncodeToString(payloadJSON)
	return header + "." + payload + ".sig"
}

func TestDateAndSplitDateRange(t *testing.T) {
	d, err := garmin.ParseDate("2026-11-15")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	if d.String() != "2026-11-15" {
		t.Fatalf("got %q, want 2026-11-15", d.String())
	}

	b, err := json.Marshal(d)
	if err != nil || string(b) != `"2026-11-15"` {
		t.Fatalf("MarshalJSON: %s, err=%v", b, err)
	}
	var d2 garmin.Date
	if err := json.Unmarshal(b, &d2); err != nil || d2.String() != "2026-11-15" {
		t.Fatalf("UnmarshalJSON: %v, err=%v", d2, err)
	}

	start := garmin.NewDate(2026, time.January, 1)
	end := garmin.NewDate(2026, time.January, 28)
	chunks := garmin.SplitDateRange(start, end, 28)
	if len(chunks) != 1 || chunks[0].Start != start || chunks[0].End != end {
		t.Fatalf("exact 28d chunks = %+v", chunks)
	}

	end90 := start.AddDays(89)
	chunks90 := garmin.SplitDateRange(start, end90, 28)
	if len(chunks90) != 4 {
		t.Fatalf("90d chunks len = %d, want 4", len(chunks90))
	}
	if chunks90[0].Start != start || chunks90[3].End != end90 {
		t.Fatalf("90d chunk bounds = %+v", chunks90)
	}
	if inv := garmin.SplitDateRange(end, start, 28); inv != nil {
		t.Fatalf("expected nil for inverted range, got %+v", inv)
	}
}

func TestNewClientValidation(t *testing.T) {
	_, err := garmin.NewClient("   ")
	if !errors.Is(err, garmin.ErrEmptyAPIKey) {
		t.Fatalf("got err %v, want ErrEmptyAPIKey", err)
	}
}

func TestTokenExchangeCachingAnd401Retry(t *testing.T) {
	var tokenCalls atomic.Int32
	tok1 := makeTestJWT(time.Now().Add(20 * time.Hour))
	tok2 := makeTestJWT(time.Now().Add(24 * time.Hour))
	var rejectTok1 atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/personalapitoken-service/personal-api/personal-api-key/token":
			if r.Method != http.MethodPost {
				t.Fatalf("token method = %s", r.Method)
			}
			if r.Header.Get("Authorization") != "ApiKey my-secret-key" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			n := tokenCalls.Add(1)
			w.Header().Set("Content-Type", "text/plain")
			if n == 1 {
				_, _ = io.WriteString(w, tok1)
			} else {
				_, _ = io.WriteString(w, tok2)
			}
		case "/biometric-service/heartRateZones/v2":
			auth := r.Header.Get("Authorization")
			if auth == "Bearer "+tok1 && rejectTok1.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if auth != "Bearer "+tok1 && auth != "Bearer "+tok2 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = io.WriteString(w, `[{"sport":"DEFAULT","maxHeartRateUsed":188}]`)
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	store := garmin.NewMemoryTokenStore()
	c, err := garmin.NewClient(
		"my-secret-key",
		garmin.WithBaseURL(srv.URL),
		garmin.WithTokenStore(store),
		garmin.WithMinRequestInterval(0),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	zones, err := c.Health.HeartRateZones(ctx)
	if err != nil || len(zones) != 1 || zones[0].MaxHR != 188 {
		t.Fatalf("first call: zones=%+v err=%v", zones, err)
	}
	// Second call should reuse cached token without hitting token endpoint.
	if _, err := c.Health.HeartRateZones(ctx); err != nil {
		t.Fatalf("second call: %v", err)
	}
	if got := tokenCalls.Load(); got != 1 {
		t.Fatalf("tokenCalls = %d, want 1", got)
	}

	// Simulate expired/revoked token -> 401 -> automatic refresh & retry.
	rejectTok1.Store(true)
	zones, err = c.Health.HeartRateZones(ctx)
	if err != nil || len(zones) != 1 {
		t.Fatalf("401 retry call failed: zones=%+v err=%v", zones, err)
	}
	if got := tokenCalls.Load(); got != 2 {
		t.Fatalf("tokenCalls after 401 = %d, want 2", got)
	}
}

func TestRateLimitErrorAndRetry(t *testing.T) {
	var dataCalls atomic.Int32
	tok := makeTestJWT(time.Now().Add(24 * time.Hour))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/personalapitoken-service/personal-api/personal-api-key/token":
			_, _ = io.WriteString(w, tok)
		case "/usersummary-service/usersummary/daily":
			if dataCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, `{"count":6589,"limit":5000}`)
				return
			}
			_, _ = io.WriteString(w, `{"calendarDate":"2026-12-01","restingHeartRate":51}`)
		}
	}))
	defer srv.Close()

	c, err := garmin.NewClient(
		"k",
		garmin.WithBaseURL(srv.URL),
		garmin.WithMinRequestInterval(0),
		garmin.WithMaxRetries(1),
	)
	if err != nil {
		t.Fatal(err)
	}

	sum, err := c.Wellness.DailySummary(context.Background(), garmin.NewDate(2026, 12, 1))
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if sum.RestingHeartRate != 51 {
		t.Fatalf("RHR = %d, want 51", sum.RestingHeartRate)
	}

	// Now test token endpoint returning JSON rate limit body.
	rlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"count":6589,"limit":5000}`)
	}))
	defer rlSrv.Close()

	rlClient, _ := garmin.NewClient("k", garmin.WithBaseURL(rlSrv.URL), garmin.WithMinRequestInterval(0))
	_, err = rlClient.ExchangeToken(context.Background())
	if !errors.Is(err, garmin.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	var apiErr *garmin.APIError
	if !errors.As(err, &apiErr) || apiErr.RateLimitCount != 6589 || apiErr.RateLimitMax != 5000 {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
}

func TestFileTokenStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")
	store := garmin.NewFileTokenStore(path)

	ctx := context.Background()
	tok, err := store.Load(ctx)
	if err != nil || tok.AccessToken != "" {
		t.Fatalf("empty load: %+v, %v", tok, err)
	}

	want := garmin.Token{
		AccessToken: "jwt-abc",
		ExpiresAt:   time.Now().Add(12 * time.Hour).UTC().Truncate(time.Second),
	}
	if err := store.Save(ctx, want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}

	got, err := store.Load(ctx)
	if err != nil || got.AccessToken != want.AccessToken || !got.ExpiresAt.Equal(want.ExpiresAt) {
		t.Fatalf("Load mismatch: got=%+v want=%+v err=%v", got, want, err)
	}

	if err := store.Clear(ctx); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	got, err = store.Load(ctx)
	if err != nil || got.AccessToken != "" {
		t.Fatalf("after Clear: %+v, %v", got, err)
	}
}

func TestAll27Endpoints(t *testing.T) {
	tok := makeTestJWT(time.Now().Add(24 * time.Hour))
	seen := make(map[string]bool)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/personalapitoken-service/personal-api/personal-api-key/token" {
			_, _ = io.WriteString(w, tok)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+tok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		seen[r.URL.Path] = true

		switch r.URL.Path {
		case "/activity-service/activity/activityTypes/simple":
			_, _ = io.WriteString(w, `[{"typeId":1,"typeKey":"running"}]`)
		case "/activitylist-service/activities/search/activities":
			if r.URL.Query().Get("limit") != "20" || r.URL.Query().Get("activityType") != "hiking" {
				t.Fatalf("bad search query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `[{"activityId":99,"activityName":"Ridge Hike","duration":3600}]`)
		case "/activity-service/activity/99":
			_, _ = io.WriteString(w, `{"activityId":99,"activityName":"Ridge Hike"}`)
		case "/activity-service/activity/99/workouts":
			_, _ = io.WriteString(w, `[{"workoutId":5,"workoutName":"Hill Repeats"}]`)
		case "/download-service/files/activity/99":
			if !strings.Contains(r.Header.Get("Accept"), "application/zip") {
				t.Fatalf("DownloadActivity missing application/zip in Accept header: %q", r.Header.Get("Accept"))
			}
			_, _ = io.WriteString(w, "PK\x03\x04dummyfitzip")
		case "/wellnessactivity-service/activity/summary/range/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `[{"calendarDate":"2026-11-01","activityType":"WALKING"}]`)
		case "/biometric-service/heartRateZones/v2":
			_, _ = io.WriteString(w, `[{"sport":"DEFAULT","maxHeartRateUsed":185}]`)
		case "/fitnessage-service/fitnessage/v2/2026-11-01":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01","fitnessAge":29.5}`)
		case "/goal-service/goal/user/effective/weightgoal/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `[{"goalWeight":74.0}]`)
		case "/hrv-service/hrv/2026-11-01":
			_, _ = io.WriteString(w, `{"hrvSummary":{"calendarDate":"2026-11-01","lastNightAvg":56}}`)
		case "/hrv-service/hrv/daily/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `{"hrvSummaries":[{"calendarDate":"2026-11-01","lastNightAvg":56,"status":"BALANCED"}]}`)
		case "/metrics-service/metrics/maxmet/daily/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `[{"calendarDate":"2026-11-01","generic":{"vo2MaxValue":51}}]`)
		case "/nutrition-service/food/logs/2026-11-01":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01"}`)
		case "/sleep-service/sleep/dailySleep":
			if r.URL.Query().Get("date") != "2026-11-01" {
				t.Fatalf("dailySleep query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"dailySleepDTO":{"sleepTimeSeconds":27000}}`)
		case "/sleep-service/sleep/dailySleepSummariesByDate":
			_, _ = io.WriteString(w, `[{"calendarDate":"2026-11-01","sleepTimeSeconds":27000}]`)
		case "/weight-service/weight/all/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `{"dateWeightList":[{"calendarDate":"2026-11-01","weight":75000}]}`)
		case "/weight-service/weight/range/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `{"dailyWeightSummaries":[{"calendarDate":"2026-11-01","weight":75000}]}`)
		case "/usersummary-service/usersummary/daily":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01","totalSteps":10200}`)
		case "/usersummary-service/v2/dailysummaries":
			_, _ = io.WriteString(w, `{"data":[{"calendarDate":"2026-11-01","heartRate":{"restingValue":52}}]}`)
		case "/usersummary-service/stats/steps/daily/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `[{"calendarDate":"2026-11-01","totalSteps":10200}]`)
		case "/usersummary-service/stats/stress/daily/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `[{"calendarDate":"2026-11-01","overallStressLevel":27}]`)
		case "/usersummary-service/stats/hydration/daily/2026-11-01/2026-11-07":
			_, _ = io.WriteString(w, `[{"calendarDate":"2026-11-01","valueInML":2200}]`)
		case "/wellness-service/wellness/bodyBattery/reports/daily":
			if r.URL.Query().Get("chunks") != "24" {
				t.Fatalf("bodyBattery query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `[{"date":"2026-11-01","charged":65,"drained":50}]`)
		case "/wellness-service/wellness/dailyHeartRate":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01","restingHeartRate":52}`)
		case "/wellness-service/wellness/daily/spo2acclimation/2026-11-01":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01","averageSpO2":97.2}`)
		case "/periodichealth-service/menstrualcycle/summary/2026-11-01":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01","cycleDay":10}`)
		case "/periodichealth-service/menstrualcycle/dayview/2026-11-01":
			_, _ = io.WriteString(w, `{"calendarDate":"2026-11-01"}`)
		default:
			t.Fatalf("unhandled endpoint %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c, err := garmin.NewClient("test-key", garmin.WithBaseURL(srv.URL), garmin.WithMinRequestInterval(0))
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	d1 := garmin.NewDate(2026, 11, 1)
	d2 := garmin.NewDate(2026, 11, 7)

	// Activities (6)
	types, err := c.Activities.ActivityTypes(ctx)
	mustOK(t, err, len(types) == 1 && len(types[0].Raw) > 0, "ActivityTypes")
	acts, err := c.Activities.SearchActivities(ctx, garmin.ActivitySearchParams{Limit: 20, ActivityType: "hiking"})
	mustOK(t, err, len(acts) == 1 && acts[0].ActivityID == 99 && len(acts[0].Raw) > 0, "SearchActivities")
	act, err := c.Activities.Activity(ctx, 99)
	mustOK(t, err, act.ActivityID == 99 && len(act.Raw) > 0, "Activity")
	wos, err := c.Activities.ActivityWorkouts(ctx, 99)
	mustOK(t, err, len(wos) == 1 && wos[0].WorkoutID == 5, "ActivityWorkouts")
	rc, err := c.Activities.DownloadActivity(ctx, 99)
	if err != nil {
		t.Fatalf("DownloadActivity: %v", err)
	}
	zipBytes, _ := io.ReadAll(rc)
	rc.Close()
	mustOK(t, nil, strings.HasPrefix(string(zipBytes), "PK"), "DownloadActivity bytes")
	was, err := c.Activities.WellnessActivitySummaryRange(ctx, d1, d2)
	mustOK(t, err, len(was) == 1, "WellnessActivitySummaryRange")

	// Health (11)
	hz, err := c.Health.HeartRateZones(ctx)
	mustOK(t, err, len(hz) == 1 && hz[0].MaxHR == 185, "HeartRateZones")
	fa, err := c.Health.FitnessAge(ctx, d1)
	mustOK(t, err, fa.FitnessAge == 29.5, "FitnessAge")
	wg, err := c.Health.WeightGoals(ctx, d1, d2)
	mustOK(t, err, len(wg) == 1 && wg[0].GoalWeight == 74.0, "WeightGoals")
	hrvDay, err := c.Health.HRV(ctx, d1)
	mustOK(t, err, hrvDay.HRVSummary.LastNightAvg == 56, "HRV")
	hrvRng, err := c.Health.HRVRange(ctx, d1, d2)
	mustOK(t, err, len(hrvRng.HRVSummaries) == 1 && len(hrvRng.HRVSummaries[0].Raw) > 0, "HRVRange")
	mm, err := c.Health.MaxMETRange(ctx, d1, d2)
	mustOK(t, err, len(mm) == 1 && mm[0].Generic.VO2Max == 51, "MaxMETRange")
	fl, err := c.Health.FoodLogs(ctx, d1)
	mustOK(t, err, fl.CalendarDate == "2026-11-01", "FoodLogs")
	ds, err := c.Health.DailySleep(ctx, d1)
	mustOK(t, err, ds.DailySleepDTO.SleepTimeSeconds == 27000, "DailySleep")
	ssr, err := c.Health.SleepSummariesRange(ctx, d1, d2)
	mustOK(t, err, len(ssr) == 1 && ssr[0].Normalized().SleepTimeSeconds == 27000, "SleepSummariesRange")
	wa, err := c.Health.WeightAll(ctx, d1, d2)
	mustOK(t, err, len(wa.DateWeightList) == 1, "WeightAll")
	wr, err := c.Health.WeightRange(ctx, d1, d2)
	mustOK(t, err, len(wr.DailyWeightSummary) == 1, "WeightRange")

	// Wellness (8)
	sum1, err := c.Wellness.DailySummary(ctx, d1)
	mustOK(t, err, sum1.TotalSteps == 10200, "DailySummary")
	sumV2, err := c.Wellness.DailySummariesV2(ctx, d1, d2)
	mustOK(t, err, len(sumV2.Data) == 1 && sumV2.Data[0].HeartRate.RestingValue == 52, "DailySummariesV2")
	steps, err := c.Wellness.StepsRange(ctx, d1, d2)
	mustOK(t, err, len(steps) == 1 && steps[0].TotalSteps == 10200, "StepsRange")
	stress, err := c.Wellness.StressRange(ctx, d1, d2)
	mustOK(t, err, len(stress) == 1 && stress[0].OverallStressLevel == 27, "StressRange")
	hyd, err := c.Wellness.HydrationRange(ctx, d1, d2)
	mustOK(t, err, len(hyd) == 1 && hyd[0].ValueInML == 2200, "HydrationRange")
	bb, err := c.Wellness.BodyBatteryRange(ctx, d1, d2, 24)
	mustOK(t, err, len(bb) == 1 && bb[0].Charged == 65, "BodyBatteryRange")
	dhr, err := c.Wellness.DailyHeartRate(ctx, d1)
	mustOK(t, err, dhr.RestingHeartRate == 52, "DailyHeartRate")
	spo2, err := c.Wellness.SpO2Acclimation(ctx, d1)
	mustOK(t, err, spo2.AverageSpO2 == 97.2, "SpO2Acclimation")

	// Women's Health (2)
	mc, err := c.WomensHealth.MenstrualCycleSummary(ctx, d1)
	mustOK(t, err, mc.CycleDay == 10, "MenstrualCycleSummary")
	mcdv, err := c.WomensHealth.MenstrualCycleDayView(ctx, d1)
	mustOK(t, err, mcdv.CalendarDate == "2026-11-01", "MenstrualCycleDayView")

	if len(seen) != 27 {
		t.Fatalf("visited %d distinct endpoints, want 27: %v", len(seen), fmt.Sprint(seen))
	}
}

func mustOK(t *testing.T, err error, cond bool, label string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s failed: %v", label, err)
	}
	if !cond {
		t.Fatalf("%s assertion failed", label)
	}
}

func TestEmptyAnd204Responses(t *testing.T) {
	tok := makeTestJWT(time.Now().Add(24 * time.Hour))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/personalapitoken-service/personal-api/personal-api-key/token" {
			_, _ = io.WriteString(w, tok)
			return
		}
		switch r.URL.Path {
		case "/hrv-service/hrv/daily/2026-01-01/2026-01-28":
			w.WriteHeader(http.StatusNoContent)
		case "/usersummary-service/v2/dailysummaries":
			_, _ = io.WriteString(w, "   \n")
		case "/sleep-service/sleep/dailySleepSummariesByDate":
			_, _ = io.WriteString(w, "null")
		case "/activitylist-service/activities/search/activities":
			w.WriteHeader(http.StatusNoContent)
		case "/usersummary-service/usersummary/daily":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c, err := garmin.NewClient("test-key", garmin.WithBaseURL(srv.URL), garmin.WithMinRequestInterval(0))
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	d1 := garmin.NewDate(2026, 1, 1)
	d2 := garmin.NewDate(2026, 1, 28)

	hrv, err := c.Health.HRVRange(ctx, d1, d2)
	mustOK(t, err, len(hrv.HRVSummaries) == 0, "HRVRange 204")

	sums, err := c.Wellness.DailySummariesV2(ctx, d1, d2)
	mustOK(t, err, len(sums.Data) == 0, "DailySummariesV2 whitespace")

	sleeps, err := c.Health.SleepSummariesRange(ctx, d1, d2)
	mustOK(t, err, len(sleeps) == 0, "SleepSummariesRange null")

	acts, err := c.Activities.SearchActivities(ctx, garmin.ActivitySearchParams{Limit: 20})
	mustOK(t, err, len(acts) == 0, "SearchActivities 204")

	sum1, err := c.Wellness.DailySummary(ctx, d1)
	mustOK(t, err, sum1.CalendarDate == "", "DailySummary 204")
}
