// Package garmin provides a zero-dependency Go client for the official
// Garmin Connect Personal API v1 (https://personal.connectapi.garmin.com).
//
// Authentication exchanges a Personal API Key (generated in Garmin Connect
// Web under Account Settings) for a short-lived Bearer JWT (typically valid
// for 24 hours). The client caches tokens in a pluggable TokenStore and
// automatically refreshes them before expiry or upon a 401 response.
//
// Endpoints are grouped by domain on *Client:
//   - client.Activities: activity search, details, workouts, and FIT downloads
//   - client.Health: HRV, sleep, weight, VO2 max / max MET, HR zones, fitness age, nutrition
//   - client.Wellness: daily summaries, steps, stress, hydration, body battery, daily HR, SpO2
//   - client.WomensHealth: menstrual cycle summary and day view
//
// Many Garmin range endpoints cap queries to roughly 28-31 days per request.
// Use SplitDateRange to break longer intervals into compliant slices.
package garmin
