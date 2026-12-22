package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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
	Today    []Prayer
	Tomorrow []Prayer
}

const (
	boldGreen  = "\x1b[1;32m"
	reset      = "\x1b[0m"
	dateFormat = "02-01-2006"
)

var client = &http.Client{Timeout: 10 * time.Second}

func fetchDay(place Place, config Config, day time.Time) (Data, error) {
	query := url.Values{
		"method":  {strconv.Itoa(config.Method)},
		"school":  {strconv.Itoa(config.School)},
		"iso8601": {"true"},
	}
	for key, values := range place.Query {
		query[key] = values
	}
	apiURL := "https://api.aladhan.com/v1/" + place.Endpoint + "/" + day.Format(dateFormat) + "?" + query.Encode()

	resp, err := client.Get(apiURL)
	if err != nil {
		return Data{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if place.Endpoint == "timingsByAddress" {
			return Data{}, fmt.Errorf("could not get prayer times for %q, check the spelling or try again later (status: %s)", place.Name, resp.Status)
		}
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

var smallWords = map[string]bool{
	"al": true, "da": true, "de": true, "del": true, "do": true, "dos": true,
	"of": true, "on": true, "the": true, "upon": true,
}

var acronyms = map[string]bool{
	"dc": true, "nyc": true, "uae": true, "uk": true, "usa": true,
}

func capitalize(word string) string {
	letters := []rune(word)
	if len(letters) > 0 {
		letters[0] = unicode.ToUpper(letters[0])
	}
	return string(letters)
}

func formatPlace(location string) string {
	if utf8.RuneCountInString(location) > 3 && location == strings.ToUpper(location) {
		location = strings.ToLower(location)
	}

	words := strings.Fields(location)
	for i, word := range words {
		if word != strings.ToLower(word) {
			continue
		}

		name := strings.TrimRight(word, ",")
		endsPart := i == len(words)-1 || name != word
		isCode := i > 0 && endsPart && utf8.RuneCountInString(name) == 2

		switch {
		case acronyms[name] || isCode:
			words[i] = strings.ToUpper(word)
		case i > 0 && smallWords[name]:
			continue
		default:
			parts := strings.Split(word, "-")
			for j, part := range parts {
				if j == 0 || !smallWords[part] {
					parts[j] = capitalize(part)
				}
			}
			words[i] = strings.Join(parts, "-")
		}
	}
	return strings.Join(words, " ")
}

func loadSchedule(place Place, config Config) (Schedule, error) {
	now := time.Now()
	today, err := fetchDay(place, config, now)
	if err != nil {
		return Schedule{}, err
	}

	zone, err := time.LoadLocation(today.Meta.Timezone)
	if err != nil {
		return Schedule{}, fmt.Errorf("could not load timezone: %w", err)
	}

	local := now.In(zone)
	if local.Format(dateFormat) != now.Format(dateFormat) {
		today, err = fetchDay(place, config, local)
		if err != nil {
			return Schedule{}, err
		}
	}

	tomorrow, err := fetchDay(place, config, local.AddDate(0, 0, 1))
	if err != nil {
		return Schedule{}, err
	}

	hijri := today.Date.Hijri
	return Schedule{
		Place:    place.Name,
		Date:     local.Format("2 Jan 2006"),
		Hijri:    hijri.Day + " " + hijri.Month.En + " " + hijri.Year,
		Today:    prayers(today.Timings),
		Tomorrow: prayers(tomorrow.Timings),
	}, nil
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
	seconds := max(0, int(d/time.Second))
	hours, minutes, seconds := seconds/3600, seconds/60%60, seconds%60

	var parts []string
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%dm", minutes))
	}
	if seconds > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%ds", seconds))
	}
	return strings.Join(parts, " ")
}

func width(text string) int {
	n := 0
	for _, r := range text {
		if !unicode.Is(unicode.Mn, r) {
			n++
		}
	}
	return n
}

func render(s Schedule, now time.Time, color bool) []string {
	current, next := s.currentAndNext(now)

	header := []string{s.Place, s.Date + " · " + s.Hijri}
	var rows []string
	for i, p := range s.Today {
		marker := "  "
		if i == current {
			marker = "▸ "
		}
		rows = append(rows, marker+fmt.Sprintf("%-10s%s", p.Name, p.Time.Format("15:04"))+"  ")
	}
	footer := []string{next.Name + " in " + countdown(next.Time.Sub(now))}

	inner := 0
	for _, section := range [][]string{header, rows, footer} {
		for _, line := range section {
			inner = max(inner, width(line))
		}
	}
	inner += 4

	border := strings.Repeat("─", inner)
	boxed := func(line, style string) string {
		space := inner - width(line)
		left := space / 2
		padded := strings.Repeat(" ", left) + line + strings.Repeat(" ", space-left)
		if style != "" {
			padded = style + padded + reset
		}
		return "│" + padded + "│"
	}

	lines := []string{"╭" + border + "╮"}
	for _, line := range header {
		lines = append(lines, boxed(line, ""))
	}
	lines = append(lines, "├"+border+"┤")
	for i, line := range rows {
		style := ""
		if color && i == current {
			style = boldGreen
		}
		lines = append(lines, boxed(line, style))
	}
	lines = append(lines, "├"+border+"┤")
	for _, line := range footer {
		lines = append(lines, boxed(line, ""))
	}
	return append(lines, "╰"+border+"╯")
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func main() {
	location := flag.String("location", "", "City to check the prayer times for. Detected from your IP address if empty.")
	setup := flag.Bool("setup", false, "Choose the calculation method and jurisprudence again.")
	flag.Parse()

	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "Error: unexpected argument, put quotes around the city: salah -location \"san jose\"")
		os.Exit(2)
	}

	config, err := resolveConfig(*setup)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	place, err := resolvePlace(*location)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	schedule, err := loadSchedule(place, config)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	lines := render(schedule, time.Now(), isTerminal(os.Stdout))
	fmt.Println("\n" + strings.Join(lines, "\n") + "\n")
}
