package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Method int `json:"method"`
	School int `json:"school"`
}

type Option struct {
	ID   int
	Name string
}

var defaultConfig = Config{Method: 2, School: 0}

var methods = []Option{
	{2, "Islamic Society of North America (ISNA)"},
	{3, "Muslim World League"},
	{4, "Umm Al-Qura University, Makkah"},
	{5, "Egyptian General Authority of Survey"},
	{1, "University of Islamic Sciences, Karachi"},
	{13, "Diyanet İşleri Başkanlığı, Turkey"},
	{15, "Moonsighting Committee Worldwide"},
	{8, "Gulf Region"},
	{16, "Dubai"},
	{9, "Kuwait"},
	{10, "Qatar"},
	{23, "Ministry of Awqaf, Jordan"},
	{18, "Tunisia"},
	{19, "Algeria"},
	{21, "Morocco"},
	{11, "Majlis Ugama Islam Singapura, Singapore"},
	{17, "Jabatan Kemajuan Islam Malaysia (JAKIM)"},
	{20, "Kementerian Agama, Indonesia"},
	{12, "Union Organization Islamic de France"},
	{22, "Comunidade Islamica de Lisboa, Portugal"},
	{14, "Spiritual Administration of Muslims of Russia"},
	{7, "Institute of Geophysics, University of Tehran"},
	{0, "Shia Ithna-Ashari, Leva Institute, Qum"},
}

var schools = []Option{
	{0, "Shafi'i, Maliki, Hanbali, Jafari (earlier Asr)"},
	{1, "Hanafi (later Asr)"},
}

func indexOf(options []Option, id int) int {
	for i, option := range options {
		if option.ID == id {
			return i
		}
	}
	return -1
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not find config directory: %w", err)
	}
	return filepath.Join(dir, "salah", "config.json"), nil
}

func loadConfig(path string) (Config, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	config := defaultConfig
	if err := json.Unmarshal(body, &config); err != nil {
		return Config{}, err
	}
	if indexOf(methods, config.Method) < 0 || indexOf(schools, config.School) < 0 {
		return Config{}, errors.New("unknown method or jurisprudence")
	}
	return config, nil
}

func saveConfig(path string, config Config) error {
	body, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(body, '\n'), 0o644)
}

func choose(input *bufio.Reader, title string, options []Option, selected int) (int, error) {
	current := max(0, indexOf(options, selected))

	fmt.Printf("\n  %s%s%s\n\n", boldGreen, title, reset)
	for i, option := range options {
		marker := " "
		if i == current {
			marker = "▸"
		}
		fmt.Printf("  %s %2d  %s\n", marker, i+1, option.Name)
	}
	fmt.Println()

	for {
		fmt.Printf("  Choose 1-%d [%d]: ", len(options), current+1)
		answer, err := input.ReadString('\n')
		if err != nil {
			fmt.Println()
			if errors.Is(err, io.EOF) {
				return 0, errors.New("setup cancelled")
			}
			return 0, fmt.Errorf("could not read answer: %w", err)
		}

		answer = strings.TrimSpace(answer)
		if answer == "" {
			return options[current].ID, nil
		}
		number, err := strconv.Atoi(answer)
		if err == nil && number >= 1 && number <= len(options) {
			return options[number-1].ID, nil
		}
		fmt.Printf("  Please enter a number from 1 to %d.\n", len(options))
	}
}

func clearScreen() {
	if isTerminal(os.Stdout) {
		fmt.Print("\x1b[H\x1b[2J")
	}
}

func runSetup(path string, config Config) (Config, error) {
	input := bufio.NewReader(os.Stdin)

	clearScreen()
	fmt.Println("\n  Welcome to salah! Press Enter to keep the marked choice.")

	method, err := choose(input, "Calculation method", methods, config.Method)
	if err != nil {
		return Config{}, err
	}

	clearScreen()
	school, err := choose(input, "Jurisprudence", schools, config.School)
	if err != nil {
		return Config{}, err
	}

	config = Config{Method: method, School: school}
	if err := saveConfig(path, config); err != nil {
		return Config{}, fmt.Errorf("could not save settings: %w", err)
	}

	clearScreen()
	fmt.Printf("\n  %sAll set!%s\n", boldGreen, reset)
	fmt.Println("  Method:        " + methods[indexOf(methods, method)].Name)
	fmt.Println("  Jurisprudence: " + schools[indexOf(schools, school)].Name)
	fmt.Println("\n  You can choose again anytime with: salah -setup")
	return config, nil
}

func resolveConfig(setup bool) (Config, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, err
	}

	config, err := loadConfig(path)
	if err == nil && !setup {
		return config, nil
	}
	if err != nil {
		config = defaultConfig
	}

	firstRun := errors.Is(err, fs.ErrNotExist)
	if err != nil && !firstRun && !setup {
		return Config{}, fmt.Errorf("could not read settings, run salah -setup to fix them: %w", err)
	}
	if firstRun && !setup && !(isTerminal(os.Stdin) && isTerminal(os.Stdout)) {
		return config, nil
	}
	return runSetup(path, config)
}
