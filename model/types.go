package model

import "time"

type Company struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Report struct {
	ID          string
	Company     string
	Type        string
	Title       string
	URL         string
	PublishedAt time.Time
	RetrievedAt time.Time
	Important   bool
}

type DiscordWebhook struct {
	Content string         `json:"content,omitempty"`
	Embeds  []DiscordEmbed `json:"embeds"`
}

type DiscordEmbed struct {
	Title       string              `json:"title"`
	Description string              `json:"description,omitempty"`
	URL         string              `json:"url,omitempty"`
	Color       int                 `json:"color"`
	Fields      []DiscordEmbedField `json:"fields,omitempty"`
	Timestamp   string              `json:"timestamp,omitempty"`
}

type DiscordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type ProcessedReport struct {
	Key  string `json:"key"`
	Sent bool   `json:"sent"`
}
