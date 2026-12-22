package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

type APIResponse struct {
	Data Data `json:"data"`
}

type Data struct {
	Timings Timings `json:"timings"`
	Date    Date    `json:"date"`
	Meta    Meta    `json:"meta"`
}

type Timings struct {
	Fajr    time.Time `json:"Fajr"`
	Dhuhr   time.Time `json:"Dhuhr"`
	Asr     time.Time `json:"Asr"`
	Maghrib time.Time `json:"Maghrib"`
	Isha    time.Time `json:"Isha"`
}

type Date struct {
	Hijri Hijri `json:"hijri"`
}

type Hijri struct {
	Day   string     `json:"day"`
	Month HijriMonth `json:"month"`
	Year  string     `json:"year"`
}

type HijriMonth struct {
	En string `json:"en"`
}

type Meta struct {
	Timezone string `json:"timezone"`
	Method   Method `json:"method"`
}

type Method struct {
	Name string `json:"name"`
}

type Prayer struct {
	Name string
	Time time.Time
}

type Schedule struct {
	Place    string
	Date     string
	Hijri    string
	Location *time.Location
	Today    []Prayer
	Tomorrow []Prayer
}

const (
	boldGreen  = "\x1b[1;32m"
	reset      = "\x1b[0m"
	clearLine  = "\x1b[K"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	dateFormat = "02-01-2006"
)

var client = &http.Client{Timeout: 10 * time.Second}

func fetchDay(location string, day time.Time) (Data, error) {
	date := day.Format(dateFormat)

	var apiURL string
	if location != "" {
		apiURL = "https://api.aladhan.com/v1/timingsByAddress/" + date + "?address=" + url.QueryEscape(location)
	} else {
		apiURL = "https://api.aladhan.com/v1/timings/" + date + "?latitude=41.88&longitude=-87.63"
	}
	apiURL += "&iso8601=true"

	resp, err := client.Get(apiURL)
	if err != nil {
		return Data{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Data{}, fmt.Errorf("API error, status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Data{}, fmt.Errorf("could not read response: %w", err)
	}

	var r APIResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return Data{}, fmt.Errorf("could not parse JSON: %w", err)
	}
	return r.Data, nil
}

func prayers(t Timings) []Prayer {
	isha := t.Isha
	if isha.Before(t.Maghrib) {
		isha = isha.AddDate(0, 0, 1)
	}
	return []Prayer{
		{"Fajr", t.Fajr},
		{"Dhuhr", t.Dhuhr},
		{"Asr", t.Asr},
		{"Maghrib", t.Maghrib},
		{"Isha", isha},
	}
}

func loadSchedule(location string) (Schedule, error) {
	now := time.Now()
	today, err := fetchDay(location, now)
	if err != nil {
		return Schedule{}, err
	}

	zone, err := time.LoadLocation(today.Meta.Timezone)
	if err != nil {
		return Schedule{}, fmt.Errorf("could not load timezone: %w", err)
	}

	local := now.In(zone)
	if local.Format(dateFormat) != now.Format(dateFormat) {
		today, err = fetchDay(location, local)
		if err != nil {
			return Schedule{}, err
		}
	}

	tomorrow, err := fetchDay(location, local.AddDate(0, 0, 1))
	if err != nil {
		return Schedule{}, err
	}

	place := location
	if place == "" {
		place = "Chicago"
	}

	hijri := today.Date.Hijri
	return Schedule{
		Place:    place,
		Date:     local.Format("2 Jan 2006"),
		Hijri:    hijri.Day + " " + hijri.Month.En + " " + hijri.Year,
		Location: zone,
		Today:    prayers(today.Timings),
		Tomorrow: prayers(tomorrow.Timings),
	}, nil
}

func (s Schedule) expired(now time.Time) bool {
	isha := s.Today[len(s.Today)-1].Time
	return now.After(isha) && now.In(s.Location).Format("2 Jan 2006") != s.Date
}

func (s Schedule) currentAndNext(now time.Time) (int, Prayer) {
	for i, p := range s.Today {
		if now.Before(p.Time) {
			return (i + len(s.Today) - 1) % len(s.Today), p
		}
	}
	for _, p := range s.Tomorrow {
		if now.Before(p.Time) {
			return len(s.Today) - 1, p
		}
	}
	return len(s.Today) - 1, s.Tomorrow[len(s.Tomorrow)-1]
}

func countdown(d time.Duration) string {
	seconds := max(0, int((d+time.Second-1)/time.Second))
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}

func render(s Schedule, now time.Time, color bool) []string {
	current, next := s.currentAndNext(now)
	divider := "  " + strings.Repeat("─", 21)

	lines := []string{
		"",
		"  " + s.Place,
		"  " + s.Date + " · " + s.Hijri,
		divider,
	}
	for i, p := range s.Today {
		row := fmt.Sprintf("%-10s%s", p.Name, p.Time.Format("15:04"))
		if i != current {
			lines = append(lines, "  "+row)
		} else if color {
			lines = append(lines, boldGreen+"▸ "+row+reset)
		} else {
			lines = append(lines, "▸ "+row)
		}
	}
	return append(lines, divider, "  "+next.Name+" in "+countdown(next.Time.Sub(now)))
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func run(location string, schedule Schedule) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	fmt.Print(hideCursor)
	defer fmt.Print(showCursor)

	var retryAt time.Time
	drawn := 0
	for {
		now := time.Now()
		if schedule.expired(now) && now.After(retryAt) {
			fresh, err := loadSchedule(location)
			if err == nil {
				schedule = fresh
			} else {
				retryAt = time.Now().Add(30 * time.Second)
			}
			now = time.Now()
		}

		if drawn > 0 {
			fmt.Printf("\x1b[%dA", drawn)
		}
		lines := render(schedule, now, true)
		fmt.Print("\r" + strings.Join(lines, clearLine+"\n") + clearLine + "\n")
		drawn = len(lines)

		select {
		case <-stop:
			return
		case <-time.After(time.Until(now.Truncate(time.Second).Add(time.Second))):
		}
	}
}

func main() {
	location := flag.String("location", "", "Location to check the prayer times.")
	flag.Parse()

	schedule, err := loadSchedule(*location)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if !isTerminal(os.Stdout) {
		fmt.Println(strings.Join(render(schedule, time.Now(), false), "\n"))
		return
	}

	run(*location, schedule)
}
