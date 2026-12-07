package main

import (
	"context"
	"fmt"
	"io"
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

	client, err := garmin.NewClient(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	acts, err := client.Activities.SearchActivities(ctx, garmin.ActivitySearchParams{Limit: 1})
	if err != nil {
		log.Fatal(err)
	}
	if len(acts) == 0 {
		fmt.Println("no activities found")
		return
	}

	act := acts[0]
	rc, err := client.Activities.DownloadActivity(ctx, act.ActivityID)
	if err != nil {
		log.Fatal(err)
	}
	defer rc.Close()

	outName := fmt.Sprintf("activity-%d.zip", act.ActivityID)
	f, err := os.Create(outName)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	n, err := io.Copy(f, rc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Saved %s (%d bytes) for %q\n", outName, n, act.ActivityName)
}
