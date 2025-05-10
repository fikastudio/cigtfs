package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const agencyID = "SarkShipping"
const DateFormat = "20060102"

var london *time.Location

func init() {
	var err error
	london, err = time.LoadLocation("Europe/London")
	if err != nil {
		panic(err)
	}
}

func writeCSV(zw *zip.Writer, filename string, records [][]string) error {
	w, err := zw.Create(filename)
	if err != nil {
		return err
	}

	wr := csv.NewWriter(w)
	wr.WriteAll(records)
	wr.Flush()
	return nil
}

func feedinfo(zw *zip.Writer, startDate, endDate time.Time, version string) error {
	return writeCSV(zw, "feed_info.txt", [][]string{
		{"feed_publisher_name", "feed_publisher_url", "feed_lang", "feed_start_date", "feed_end_date", "feed_version", "feed_contact_email"},
		{"Byron Williams", "https://www.112percent.com", "en", startDate.Format(DateFormat), endDate.Format(DateFormat), version, "byron@112percent.com"},
	})
}

func agency(zw *zip.Writer) error {
	return writeCSV(zw, "agency.txt", [][]string{
		{"agency_id", "agency_name", "agency_url", "agency_timezone", "agency_phone", "agency_lang"},
		{agencyID, "SarkShipping", "https://www.sarkshipping.gg", "Europe/London", "+441481724059", "en"},
	})
}

func stops(zw *zip.Writer) error {
	return writeCSV(zw, "stops.txt", [][]string{
		{"stop_id", "level_id", "stop_name", "stop_lat", "stop_lon", "location_type", "parent_station"},
		{"GY", "", "St. Peter Port", "49.457736583848146", "-2.5307092586006457", "0", ""},
		{"SA", "", "Maseline Harbour", "49.4320675", "-2.342715", "0", ""},
	})
}

type RouteID string

const GYSA = "GYSA"
const SAGY = "SAGY"

func routes(zw *zip.Writer) error {
	return writeCSV(zw, "routes.txt", [][]string{
		{"route_id", "route_short_name", "route_long_name", "route_desc", "route_type", "agency_id"},
		{GYSA, "To Sark", "Guernsey to Sark", "", "4", "SarkShipping"},
		{SAGY, "To Guernsey", "Sark to Guernsey", "", "4", "SarkShipping"},
	})
}

func trips(t *Timetable) [][]string {
	rows := [][]string{}

	for _, s := range t.services {
		rows = append(rows, s.ToTrip())
	}

	return rows
}

func calendar(t *Timetable) [][]string {
	rows := [][]string{}

	for _, s := range t.services {
		rows = append(rows, s.ToService())
	}

	return rows
}

func exceptions(t *Timetable) [][]string {
	rows := [][]string{}

	for _, expt := range t.Exceptions {
		for _, svc := range t.services {
			rows = append(rows, []string{
				svc.ID(), expt.Format(DateFormat), "2",
			})

		}
	}

	return rows
}

func stopTimes(t *Timetable) [][]string {
	rows := [][]string{}

	for _, s := range t.services {
		for _, st := range s.ToStopTimes() {
			rows = append(rows, st)
		}
	}

	return rows
}

type Service struct {
	RouteID     RouteID
	StartDate   time.Time
	EndDate     time.Time
	StartStopID string
	EndStopID   string

	Time      string
	Monday    bool
	Tuesday   bool
	Wednesday bool
	Thursday  bool
	Friday    bool
	Saturday  bool
	Sunday    bool
}

func bs(b bool) string {
	if b {
		return "1"
	}

	return "0"
}

func (s Service) ToTrip() []string {
	// {"route_id,service_id,trip_id"},

	return []string{s.TripID(), string(s.RouteID), s.ID(), "1"}
}

func (s Service) ToStopTimes() [][]string {
	// {"trip_id","arrival_time","departure_time","stop_id","stop_sequence", "timepoint"},

	parsed, err := time.Parse("15:04", s.Time)
	if err != nil {
		panic(err)
	}

	departure := s.StartDate.Truncate(time.Hour).Add(time.Duration(parsed.Hour())*time.Hour + time.Duration(parsed.Minute())*time.Minute)
	arrival := departure.Add(time.Minute * 50)

	return [][]string{
		{s.TripID(), departure.Format("15:04:05"), departure.Format("15:04:05"), s.StartStopID, "1", "1"},
		{s.TripID(), arrival.Format("15:04:05"), arrival.Format("15:04:05"), s.EndStopID, "2", "1"},
	}
}

func (s Service) ToService() []string {

	// {"service_id", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "start_date", "end_date"},

	return []string{s.ID(), bs(s.Monday), bs(s.Tuesday), bs(s.Wednesday), bs(s.Thursday), bs(s.Friday), bs(s.Saturday), bs(s.Sunday), s.StartDate.Format(DateFormat), s.EndDate.Format(DateFormat)}
}

func (s Service) ID() string {
	b, _ := json.Marshal(s)

	h := sha1.New()
	h.Write(b)

	return "svc_" + fmt.Sprintf("%x", h.Sum(nil))[:12]
}

func (s Service) TripID() string {
	b, _ := json.Marshal(s)

	h := sha1.New()
	h.Write(b)

	return "trip_" + fmt.Sprintf("%x", h.Sum(nil))[:12]
}

type Timetable struct {
	RouteID    RouteID
	StartDate  time.Time
	EndDate    time.Time
	Exceptions []time.Time

	services []Service
}

func (t *Timetable) Add(s Service) {
	s.RouteID = t.RouteID
	s.StartDate = t.StartDate
	s.EndDate = t.EndDate

	if s.RouteID == GYSA {
		s.StartStopID = "GY"
		s.EndStopID = "SA"
	} else {
		s.StartStopID = "SA"
		s.EndStopID = "GY"
	}

	t.services = append(t.services, s)
}

func (t *Timetable) AddDaily(ti string) {
	s := Service{
		RouteID:   t.RouteID,
		StartDate: t.StartDate,
		EndDate:   t.EndDate,

		Time:      ti,
		Monday:    true,
		Tuesday:   true,
		Wednesday: true,
		Thursday:  true,
		Friday:    true,
		Saturday:  true,
		Sunday:    true,
	}

	if s.RouteID == GYSA {
		s.StartStopID = "GY"
		s.EndStopID = "SA"
	} else {
		s.StartStopID = "SA"
		s.EndStopID = "GY"
	}

	t.services = append(t.services, s)
}

func generate() ([]byte, error) {
	var b []byte
	buf := bytes.NewBuffer(b)

	zw := zip.NewWriter(buf)
	if err := agency(zw); err != nil {
		panic(err)
	}
	if err := stops(zw); err != nil {
		panic(err)
	}
	if err := routes(zw); err != nil {
		panic(err)
	}

	var earliest, latest time.Time

	rtrips := [][]string{
		{"trip_id", "route_id", "service_id", "bikes_allowed"},
	}
	rstopTimes := [][]string{
		{"trip_id", "arrival_time", "departure_time", "stop_id", "stop_sequence", "timepoint"},
	}
	rcalendars := [][]string{
		{"service_id", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "start_date", "end_date"},
	}
	rcalendarDates := [][]string{
		{"service_id", "date", "exception_type"},
	}

	for idx, t := range Timetables() {
		fmt.Println(t.StartDate.Format(time.DateOnly), "->", t.EndDate.Format(time.DateOnly))
		if idx == 0 || t.StartDate.Before(earliest) {
			earliest = t.StartDate
		}
		if t.EndDate.After(latest) {
			latest = t.EndDate
		}

		rtrips = append(rtrips, trips(&t)...)
		rstopTimes = append(rstopTimes, stopTimes(&t)...)
		rcalendars = append(rcalendars, calendar(&t)...)
		rcalendarDates = append(rcalendarDates, exceptions(&t)...)
	}

	writeCSV(zw, "stop_times.txt", rstopTimes)
	writeCSV(zw, "calendar.txt", rcalendars)
	writeCSV(zw, "trips.txt", rtrips)
	writeCSV(zw, "calendar_dates.txt", rcalendarDates)

	if err := feedinfo(zw, earliest, latest, time.Now().Format(time.RFC3339)); err != nil {
		panic(err)
	}

	if err := zw.Close(); err != nil {
		panic(err)
	}

	return buf.Bytes(), nil
}

func main() {
	buf, err := generate()

	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil {
		panic(err)
	}

	for _, f := range zr.File {
		r, err := f.Open()
		defer r.Close()
		if err != nil {
			panic(err)
		}

		all, err := io.ReadAll(r)
		if err != nil {
			panic(err)
		}

		os.WriteFile("out/"+f.Name, all, 0644)
	}

	http.HandleFunc("/v1.zip", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("GET", r.URL.Path, r.RemoteAddr)
		w.WriteHeader(http.StatusOK)
		w.Header().Set("content-type", "application/zip")
		w.Write(buf)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))

}
