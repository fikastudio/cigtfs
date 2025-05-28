package main

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v2"
)

//go:embed schedules.json version.txt
var localfs embed.FS

type ScheduleWrapper struct {
	FeedVersion time.Time  `json:"feedVersion"`
	Schedules   []Schedule `json:"schedules"`
}

type Schedule struct {
	StartDate      string              `json:"startDate"`
	EndDate        string              `json:"endDate"`
	DepartGuernsey map[string][]string `json:"departGuernsey"`
	DepartSark     map[string][]string `json:"departSark"`
}

func generate(tmpDir string) (string, time.Time) {
	// Load JSON
	file, err := localfs.Open("schedules.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Load JSON
	versionFile, err := localfs.ReadFile("version.txt")
	if err != nil {
		panic(err)
	}

	var schedules ScheduleWrapper
	err = json.NewDecoder(file).Decode(&schedules)
	if err != nil {
		panic(err)
	}

	version := fmt.Sprintf("%s+%s", schedules.FeedVersion.Format(time.RFC3339), string(versionFile))

	futureSchedules := removeExpired(schedules.Schedules)

	writeAgency(tmpDir)
	writeStops(tmpDir)
	writeRoutes(tmpDir)
	writeCalendar(tmpDir, futureSchedules)
	writeTripsAndStopTimes(tmpDir, futureSchedules)
	writeFeedInfo(tmpDir, version, futureSchedules)

	return version, schedules.FeedVersion
}

func removeExpired(schedules []Schedule) []Schedule {
	newSch := []Schedule{}

	for _, sch := range schedules {
		ed, _ := time.Parse("2006-01-02", sch.EndDate)

		if ed.Before(time.Now()) {
			fmt.Println("skipping schedule", sch.StartDate, sch.EndDate, "expired")
			continue
		}

		newSch = append(newSch, sch)
	}

	return newSch
}

func writeFeedInfo(dir string, feedVersion string, schedules []Schedule) {
	var startDate, endDate time.Time

	for _, sch := range schedules {
		sd, _ := time.Parse("2006-01-02", sch.StartDate)
		ed, _ := time.Parse("2006-01-02", sch.EndDate)

		if startDate.IsZero() || sd.Before(startDate) {
			startDate = sd
		}

		if endDate.IsZero() || ed.After(endDate) {
			endDate = ed
		}
	}

	writeCSV(dir, "feed_info.txt", [][]string{
		{"feed_publisher_name", "feed_publisher_url", "feed_lang", "feed_start_date", "feed_end_date", "feed_version", "feed_contact_email"},
		{"Byron Williams", "https://fika.studio", "en", startDate.Format("20060102"), endDate.Format("20060102"), feedVersion, "byron@fika.studio"},
	})
}

func writeAgency(dir string) {
	writeCSV(dir, "agency.txt", [][]string{
		{"agency_id", "agency_name", "agency_url", "agency_timezone", "agency_phone", "agency_lang"},
		{"SarkShipping", "Sark Shipping", "https://www.sarkshipping.gg", "Europe/London", "+441481724059", "en"},
	})
}

func writeStops(dir string) {
	writeCSV(dir, "stops.txt", [][]string{
		{"stop_id", "level_id", "stop_name", "stop_lat", "stop_lon", "location_type", "parent_station"},
		{"GY", "", "St. Peter Port", "49.457736583848146", "-2.5307092586006457", "0", ""},
		{"SA", "", "Maseline Harbour", "49.4320675", "-2.342715", "0", ""},
	})
}

func writeRoutes(dir string) {
	writeCSV(dir, "routes.txt", [][]string{
		{"route_id", "agency_id", "route_short_name", "route_long_name", "route_type"},
		{"1", "SarkShipping", "SS1", "Guernsey to Sark Ferry", "4"},
	})
}

func writeCalendar(dir string, schedules []Schedule) {
	records := [][]string{
		{"service_id", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "start_date", "end_date"},
	}
	for i, s := range schedules {
		records = append(records, []string{
			"service" + strconv.Itoa(i+1),
			"1", "1", "1", "1", "1", "1", "1", // assuming daily service
			formatDate(s.StartDate),
			formatDate(s.EndDate),
		})
	}
	writeCSV(dir, "calendar.txt", records)
}

func writeTripsAndStopTimes(dir string, schedules []Schedule) {
	trips := [][]string{
		{"route_id", "service_id", "trip_id", "bikes_allowed"},
	}
	stopTimes := [][]string{
		{"trip_id", "arrival_time", "departure_time", "stop_id", "stop_sequence"},
	}

	tripCounter := 1
	for i, s := range schedules {
		serviceID := "service" + strconv.Itoa(i+1)

		for _, times := range s.DepartGuernsey {
			for _, t := range times {
				tripID := "trip" + strconv.Itoa(tripCounter)
				trips = append(trips, []string{"1", serviceID, tripID, "2"})
				stopTimes = append(stopTimes, []string{tripID, t + ":00", t + ":00", "GY", "1"})
				// Assume ~55 minutes crossing time
				stopTimes = append(stopTimes, []string{tripID, addMinutes(t, 55) + ":00", addMinutes(t, 55) + ":00", "SA", "2"})
				tripCounter++
			}
		}
		for _, times := range s.DepartSark {
			for _, t := range times {
				tripID := "trip" + strconv.Itoa(tripCounter)
				trips = append(trips, []string{"1", serviceID, tripID, "2"})
				stopTimes = append(stopTimes, []string{tripID, t + ":00", t + ":00", "SA", "1"})
				stopTimes = append(stopTimes, []string{tripID, addMinutes(t, 55) + ":00", addMinutes(t, 55) + ":00", "GY", "2"})
				tripCounter++
			}
		}
	}
	writeCSV(dir, "trips.txt", trips)
	writeCSV(dir, "stop_times.txt", stopTimes)
}

func writeCSV(dir string, filename string, records [][]string) {
	file, err := os.Create(path.Join(dir, filename))
	if err != nil {
		panic(err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()
	for _, record := range records {
		writer.Write(record)
	}
}

func formatDate(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		panic(err)
	}
	return t.Format("20060102")
}

func addMinutes(hhmm string, mins int) string {
	t, _ := time.Parse("15:04", hhmm)
	return t.Add(time.Duration(mins) * time.Minute).Format("15:04")
}

func main() {
	tmpDir, err := os.MkdirTemp("", "")
	if err != nil {
		panic(err)
	}

	version, lastMod := generate(tmpDir)

	var b []byte
	buf := bytes.NewBuffer(b)
	zw := zip.NewWriter(buf)
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		w, err := zw.Create(entry.Name())
		if err != nil {
			panic(err)
		}

		b2, err := os.ReadFile(path.Join(tmpDir, entry.Name()))
		if err != nil {
			panic(err)
		}

		_, err = w.Write(b2)
		if err != nil {
			panic(err)
		}
	}
	err = zw.Flush()
	if err != nil {
		panic(err)
	}
	err = zw.Close()
	if err != nil {
		panic(err)
	}

	logger := httplog.NewLogger("api", httplog.Options{
		// JSON:             os.Getenv(),
		LogLevel:         slog.LevelDebug,
		Concise:          true,
		RequestHeaders:   true,
		MessageFieldName: "message",
		// TimeFieldFormat: time.RFC850,
		Tags: map[string]string{
			"version": "v1.0-81aa4244d9fc8076a",
			"env":     "dev",
		},
		QuietDownRoutes: []string{
			"/",
			"/ping",
		},
		QuietDownPeriod: 10 * time.Second,
		// SourceFieldName: "source",
	})

	// Service
	r := chi.NewRouter()
	r.Use(httplog.RequestLogger(logger))
	r.Use(middleware.Heartbeat("/ping"))

	// r.Use(func(next http.Handler) http.Handler {
	// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 		ctx := r.Context()
	// 		httplog.LogEntrySetField(ctx, "user", slog.StringValue("user1"))
	// 		next.ServeHTTP(w, r.WithContext(ctx))
	// 	})
	// })

	r.Get("/v1.zip", func(w http.ResponseWriter, r *http.Request) {
		etag := fmt.Sprintf(`"%s"`, version)
		if r.Header.Get("if-none-match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		if r.Header.Get("if-modified-since") != "" {
			isModSince, err := time.Parse(http.TimeFormat, r.Header.Get("if-modified-since"))
			if err == nil {
				if isModSince.Equal(lastMod) || lastMod.Before(isModSince) {
					w.WriteHeader(http.StatusNotModified)
					return
				}
			}
		}

		w.Header().Set("content-type", "application/zip")
		w.Header().Set("etag", etag)
		w.Header().Set("last-modified", lastMod.Format(http.TimeFormat))
		w.WriteHeader(http.StatusOK)
		w.Write(buf.Bytes())
	})

	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))

}
