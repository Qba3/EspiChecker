package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Config struct {
	ReportsWebhookURLs   []string `json:"reports_webhook_urls"`
	HealthWebhookURLs    []string `json:"health_webhook_urls"`
	TargetURL            string   `json:"target_url"`
	CheckIntervalSeconds int      `json:"check_interval_seconds"`
	DBFile               string   `json:"db_file"`
}

type Report struct {
	ID    string `json:"id"`
	Date  string `json:"date"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type DiscordEmbedField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type DiscordEmbed struct {
	Title  string              `json:"title"`
	URL    string              `json:"url"`
	Fields []DiscordEmbedField `json:"fields"`
	Color  int                 `json:"color"`
}

type DiscordWebhook struct {
	Content string         `json:"content"`
	Embeds  []DiscordEmbed `json:"embeds"`
}

func main() {
	config, err := loadConfig("config.json")
	if err != nil {
		log.Fatalf("Błąd ładowania konfiguracji: %v", err)
	}

	processedIDs, err := loadProcessedIDs(config.DBFile)
	if err != nil {
		log.Printf("Nie udało się załadować bazy danych (prawdopodobnie nowa): %v", err)
		processedIDs = make([]string, 0)
	}

	ticker := time.NewTicker(time.Duration(config.CheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	fmt.Println("Bot wystartował. Sprawdzanie co", config.CheckIntervalSeconds, "sekund.")

	for range ticker.C {
		fmt.Printf("[%s] Sprawdzanie raportów...\n", time.Now().Format("15:04:05"))
		reports, err := fetchReports(config.TargetURL)

		// Wysyłamy health check niezależnie od wyniku (tak jak w opisie - po próbie odczytu)
		sendHealthCheck(config.HealthWebhookURLs, err == nil)

		if err != nil {
			log.Printf("Błąd podczas pobierania raportów: %v", err)
			continue
		}

		newReports := make([]Report, 0)
		for _, r := range reports {
			if !slices.Contains(processedIDs, r.ID) {
				newReports = append(newReports, r)
				processedIDs = append(processedIDs, r.ID)
			}
		}

		if len(newReports) > 0 {
			fmt.Printf("Znaleziono %d nowych raportów.\n", len(newReports))
			for _, nr := range newReports {
				sendToDiscord(config.ReportsWebhookURLs, nr)
			}
			saveProcessedIDs(config.DBFile, processedIDs)
		}
	}
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func loadProcessedIDs(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(data, &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func saveProcessedIDs(path string, ids []string) {
	data, _ := json.Marshal(ids)
	os.WriteFile(path, data, 0644)
}

func fetchReports(url string) ([]Report, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("kod statusu HTTP: %d", res.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, err
	}

	var reports []Report
	doc.Find(".jet-listing-grid__item").Each(func(i int, s *goquery.Selection) {
		id, exists := s.Attr("data-post-id")
		if !exists {
			return
		}

		title := strings.TrimSpace(s.Find(".elementor-heading-title").Text())
		date := strings.TrimSpace(s.Find(".elementor-widget-text-editor").First().Text())
		reportURL, _ := s.Find("a.elementor-button").Attr("href")

		reports = append(reports, Report{
			ID:    id,
			Title: title,
			Date:  date,
			URL:   reportURL,
		})
	})

	return reports, nil
}

func sendToDiscord(webhooks []string, r Report) {
	payload := DiscordWebhook{
		Embeds: []DiscordEmbed{
			{
				Title: "Nowy Raport ESPI: " + r.Title,
				URL:   r.URL,
				Color: 3066993, // Zielony
				Fields: []DiscordEmbedField{
					{Name: "Data", Value: r.Date},
					{Name: "URL", Value: r.URL},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	for _, url := range webhooks {
		http.Post(url, "application/json", bytes.NewBuffer(body))
	}
}

func sendHealthCheck(webhooks []string, success bool) {
	status := "DZIAŁA"
	color := 3066993 // Zielony
	if !success {
		status = "BŁĄD ODCZYTU STRONY"
		color = 15158332 // Czerwony
	}

	payload := DiscordWebhook{
		Embeds: []DiscordEmbed{
			{
				Title: "Health Check - Bioceltix Bot",
				Color: color,
				Fields: []DiscordEmbedField{
					{Name: "Status", Value: status},
					{Name: "Czas", Value: time.Now().Format("2006-01-02 15:04:05")},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	for _, url := range webhooks {
		http.Post(url, "application/json", bytes.NewBuffer(body))
	}
}
