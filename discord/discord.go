package discord

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"EspiChecker/model"
)

const (
	colorBlue   = 3447003
	colorYellow = 16776960
	colorGreen  = 3066993
	colorRed    = 15158332
)

func SendReport(webhooks []string, report model.Report) error {
	color := colorBlue
	title := fmt.Sprintf("Nowy raport - %s", report.Company)

	if report.Important {
		color = colorYellow
		title += " • WAŻNY ⭐⭐⭐"
	}

	fields := []model.DiscordEmbedField{
		{
			Name:   "🏢 Spółka",
			Value:  report.Company,
			Inline: true,
		},
		{
			Name:   "📄 Typ",
			Value:  report.Type,
			Inline: true,
		},
		{
			Name:   "📅 Data publikacji",
			Value:  report.PublishedAt.Format("02.01.2006 15:04"),
			Inline: true,
		},
		{
			Name:   "🕒 Wykryto",
			Value:  report.RetrievedAt.Format("02.01.2006 15:04:05"),
			Inline: true,
		},
		{
			Name:   "🔗 Link",
			Value:  report.URL,
			Inline: false,
		},
	}

	payload := model.DiscordWebhook{
		Embeds: []model.DiscordEmbed{
			{
				Title:       title,
				Description: report.Title,
				Color:       color,
				Fields:      fields,
				Timestamp:   report.RetrievedAt.Format(time.RFC3339),
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for _, webhook := range webhooks {
		req, err := http.NewRequest(http.MethodPost, webhook, bytes.NewReader(body))
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return err
		}

		resp.Body.Close()

		if resp.StatusCode >= 300 {
			return fmt.Errorf("discord returned %d", resp.StatusCode)
		}
	}

	return nil
}

func SendHealthcheck(webhooks []string, success bool) error {
	color := colorGreen
	status := "OK"

	if !success {
		color = colorRed
		status = "BŁĄD"
	}

	payload := model.DiscordWebhook{
		Embeds: []model.DiscordEmbed{
			{
				Title: "Healthcheck",
				Color: color,
				Fields: []model.DiscordEmbedField{
					{
						Name:   "Status",
						Value:  status,
						Inline: true,
					},
					{
						Name:   "Czas",
						Value:  time.Now().Format("02.01.2006 15:04:05"),
						Inline: true,
					},
				},
				Timestamp: time.Now().Format(time.RFC3339),
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for _, webhook := range webhooks {
		req, err := http.NewRequest(http.MethodPost, webhook, bytes.NewReader(body))
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return err
		}

		resp.Body.Close()

		if resp.StatusCode >= 300 {
			return fmt.Errorf("discord returned %d", resp.StatusCode)
		}
	}

	return nil
}
