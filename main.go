package main

import (
	"EspiChecker/config"
	"EspiChecker/discord"
	"EspiChecker/fetcher"
	"EspiChecker/model"
	"EspiChecker/storage"
	"log"
	"sort"
	"time"
)

const historicalReportMaxAge = 30 * time.Minute

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("cannot load config: %v", err)
	}

	processed, err := storage.Load(cfg.DBFile)
	if err != nil {
		log.Printf("storage not found, initializing...")

		processed = make(map[string]model.ProcessedReport)

		for _, company := range cfg.Companies {
			reports, fetchErr := fetcher.FetchReports(company)
			if fetchErr != nil {
				log.Fatalf("[%s] initialization failed: %v", company.Name, fetchErr)
			}

			for _, report := range reports {
				key := storage.ReportKey(report.Company, report.ID)

				processed[key] = model.ProcessedReport{
					Key:  key,
					Sent: true,
				}
			}

			log.Printf("[%s] initialized with %d existing reports", company.Name, len(reports))
		}

		if err := storage.Save(cfg.DBFile, processed); err != nil {
			log.Fatalf("cannot initialize storage: %v", err)
		}

		log.Println("Initialization complete. Monitoring only new reports.")
	}

	run := func() {
		now := time.Now()
		success := true
		changed := false

		for _, company := range cfg.Companies {
			reports, err := fetcher.FetchReports(company)
			if err != nil {
				success = false
				log.Printf("[%s] fetch error: %v", company.Name, err)
				continue
			}

			sort.Slice(reports, func(i, j int) bool {
				return reports[i].PublishedAt.Before(reports[j].PublishedAt)
			})

			log.Printf("[%s] found %d reports", company.Name, len(reports))

			for _, report := range reports {
				key := storage.ReportKey(report.Company, report.ID)

				saved, exists := processed[key]

				if exists && saved.Sent {
					continue
				}

				if !exists {
					saved = model.ProcessedReport{
						Key:  key,
						Sent: false,
					}
					processed[key] = saved
					changed = true
				}

				if isHistoricalReport(report, now, historicalReportMaxAge) {
					log.Printf(
						"[%s] skipping historical report older than %s: %s",
						report.Company,
						historicalReportMaxAge,
						report.Title,
					)

					saved.Sent = true
					processed[key] = saved
					changed = true

					continue
				}

				log.Printf("[%s] sending report: %s", report.Company, report.Title)

				err = discord.SendReport(cfg.ReportsWebhookURLs, report)
				if err != nil {
					log.Printf("[%s] discord error: %v", report.Company, err)
					continue
				}

				saved.Sent = true
				processed[key] = saved
				changed = true

				log.Printf("[%s] report sent successfully", report.Company)
			}
		}

		if changed {
			if err := storage.Save(cfg.DBFile, processed); err != nil {
				log.Printf("cannot save storage: %v", err)
			}
		}

		if err := discord.SendHealthcheck(cfg.HealthWebhookURLs, success); err != nil {
			log.Printf("healthcheck error: %v", err)
		}
	}

	run()

	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		run()
	}
}

func isHistoricalReport(report model.Report, now time.Time, maxAge time.Duration) bool {
	if report.PublishedAt.IsZero() {
		return false
	}

	return now.Sub(report.PublishedAt) > maxAge
}
