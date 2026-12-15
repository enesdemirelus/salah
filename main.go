package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)


func main() {
	location := flag.String("location", "chicago", "Location to check the prayer times.")
	flag.Parse()

	address := url.QueryEscape(*location)

	url := "https://api.aladhan.com/v1/timingsByAddress/14-12-2026?address=" + address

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

	fmt.Println(string(body))
	
}