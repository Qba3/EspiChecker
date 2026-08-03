package fetcher

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"EspiChecker/model"

	"github.com/PuerkitoBio/goquery"
)

var reportIDRegex = regexp.MustCompile(`-(\d+)\.html`)

func FetchReports(company model.Company) ([]model.Report, error) {
	req, err := http.NewRequest(http.MethodGet, company.URL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36",
	)
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Accept-Language", "pl-PL,pl;q=0.9")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	reports := make([]model.Report, 0)

	doc.Find(".m-quotes-announcements-list__item").Each(func(i int, s *goquery.Selection) {
		title := strings.TrimSpace(
			s.Find(".m-quotes-announcements-item__anchor").Text(),
		)
		if title == "" {
			return
		}

		url, exists := s.Find(".m-quotes-announcements-item__anchor").Attr("href")
		if !exists {
			return
		}

		dateText := strings.TrimSpace(
			s.Find(".m-quotes-announcements-item__date").Text(),
		)
		var publishedAt time.Time

		publishedAt, err = time.Parse("02.01.2006 15:04", dateText)
		if err != nil {
			publishedAt, err = time.Parse("02.01.2006", dateText)
			if err != nil {
				fmt.Println("SKIP: bad date:", err)
				return
			}
		}

		reportType := strings.ToUpper(
			strings.TrimSpace(
				s.Find(".a-quotes-badge.-white.-source .value").Text(),
			),
		)

		important := s.Find(".a-quotes-badge.-orange-500.-priority").Length() > 0

		id := extractReportID(url)
		if id == "" {
			return
		}

		reports = append(reports, model.Report{
			ID:          id,
			Company:     company.Name,
			Type:        reportType,
			Title:       title,
			URL:         url,
			PublishedAt: publishedAt,
			RetrievedAt: time.Now(),
			Important:   important,
		})
	})

	return reports, nil
}

func extractReportID(url string) string {
	match := reportIDRegex.FindStringSubmatch(url)
	if len(match) != 2 {
		return ""
	}

	return match[1]
}
