package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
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
	Fajr    string `json:"Fajr"`
	Dhuhr   string `json:"Dhuhr"`
	Asr     string `json:"Asr"`
	Maghrib string `json:"Maghrib"`
	Isha    string `json:"Isha"`
}

type Date struct {
	Readable string `json:"readable"`
	Hijri    Hijri  `json:"hijri"`
}

type Hijri struct {
	Date  string     `json:"date"` 
	Month HijriMonth `json:"month"`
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


func main() {
	location := flag.String("location", "chicago", "Location to check the prayer times.")
	flag.Parse()

	address := url.QueryEscape(*location)
	now := time.Now()
	date := now.Format("02-01-2006")

	url := "https://api.aladhan.com/v1/timingsByAddress/" + date + "?address=" + address

	resp, err := http.Get(url)

	if err != nil {
		fmt.Println("Request failed:", err)
		os.Exit(1)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println("API error, status:", resp.Status)
		os.Exit(1)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Could not read response:", err)
		os.Exit(1)
	}

	var r APIResponse
	err = json.Unmarshal(body, &r)
	if err != nil {
		fmt.Println("Could not parse JSON:", err)
		os.Exit(1)
	}

	fmt.Println("Fajr:",r.Data.Timings.Fajr)
	fmt.Println("Dhuhr:",r.Data.Timings.Dhuhr) 
	fmt.Println("Asr:",r.Data.Timings.Asr) 
	fmt.Println("Maghrib:",r.Data.Timings.Maghrib) 
	fmt.Println("Isha:",r.Data.Timings.Isha)        
 
	
}