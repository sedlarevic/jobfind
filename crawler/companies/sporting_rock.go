package companies

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"jobfind/model"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Title   string `xml:"title"`
	URL     string `xml:"id"`
	Content string `xml:"content"`
}

func CrawlSportingRock(url string) ([]model.CrawledJob, error) {
	feedURL := strings.TrimRight(url, "/") + "/feed.xml"

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(feedURL)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Errorf("request %s returned HTTP status %d", url, resp.StatusCode)
	}

	var feed atomFeed

	err = xml.NewDecoder(resp.Body).Decode(&feed)
	if err != nil {
		return nil, err
	}

	var jobs []model.CrawledJob
	var errs []error

	for _, entry := range feed.Entries {
		desc, err := stripHTML(entry.Content)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		title := strings.TrimSpace(entry.Title)
		jobUrl := strings.TrimSpace(entry.URL)

		if title == "" || jobUrl == "" || desc == "" {
			errs = append(errs, fmt.Errorf("missing job title, description or URL"))
			continue
		}

		job := model.CrawledJob{
			Title:       title,
			Description: desc,
			URL:         jobUrl,
		}
		jobs = append(jobs, job)
	}

	return jobs, errors.Join(errs...)
}

func stripHTML(input string) (string, error) {
	z := html.NewTokenizer(strings.NewReader(input))
	var b strings.Builder

	for {
		tt := z.Next()

		switch tt {

		case html.ErrorToken:
			if z.Err() == io.EOF {
				return strings.TrimSpace(b.String()), nil
			}
			return strings.TrimSpace(b.String()), fmt.Errorf("error during HTML strip", z.Err())

		case html.TextToken:
			text := z.Token().Data
			if text != "" {
				b.WriteString(text)
			}

		case html.StartTagToken, html.SelfClosingTagToken:
			tn, _ := z.TagName()
			switch string(tn) {
			case "li":
				b.WriteString("\n- ")
			case "br":
				b.WriteString("\n")
			}

		case html.EndTagToken:
			tn, _ := z.TagName()
			switch string(tn) {
			case "p", "h1", "h2", "h3", "h4", "ul", "ol", "div":
				b.WriteString("\n")
			}

		}
	}
}
