package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/josephferrero/garmin-personal-go"
)

func main() {
	apiKey := os.Getenv("GARMIN_PERSONAL_API_KEY")
	if apiKey == "" {
		log.Fatal("set GARMIN_PERSONAL_API_KEY")
	}

	client, err := garmin.NewClient(
		apiKey,
		garmin.WithTokenStore(garmin.NewFileTokenStore(".garmin-token.json")),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	today := garmin.Today()
	weekAgo := today.AddDays(-6)

	hrv, err := client.Health.HRVRange(ctx, weekAgo, today)
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range hrv.HRVSummaries {
		fmt.Printf("%s  HRV=%.0f ms (%s)\n", s.CalendarDate, s.LastNightAvg, s.Status)
	}

	sums, err := client.Wellness.DailySummariesV2(ctx, weekAgo, today)
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range sums.Data {
		fmt.Printf("%s  RHR=%d bpm  Steps=%d  Stress=%d\n",
			d.CalendarDate, d.HeartRate.RestingValue, d.Movement.Steps.Value, d.Stress.AvgLevel)
	}
}
