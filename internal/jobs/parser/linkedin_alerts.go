package parser

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	linkedinJobURLRegex = regexp.MustCompile(`(?i)linkedin\.com/(?:comm/)?jobs/view/(\d+)`)
	whitespaceRegex     = regexp.MustCompile(`\s+`)
)

// ParsedJob merepresentasikan satu item lowongan hasil parsing HTML email alert LinkedIn.
type ParsedJob struct {
	LinkedInJobID string
	Title         string
	Company       string
	Location      *string
}

// LinkedInAlertParser memparse HTML email notifikasi pekerjaan LinkedIn.
type LinkedInAlertParser struct {
	logger *slog.Logger
}

// NewLinkedInAlertParser membuat instance parser email alert LinkedIn.
func NewLinkedInAlertParser(logger *slog.Logger) *LinkedInAlertParser {
	return &LinkedInAlertParser{logger: logger}
}

// Parse mengekstrak daftar lowongan dari HTML email alert LinkedIn.
func (p *LinkedInAlertParser) Parse(htmlBody string) ([]ParsedJob, error) {
	if strings.TrimSpace(htmlBody) == "" {
		return nil, errors.New("isi email HTML kosong")
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("gagal memparse HTML email: %w", err)
	}

	var results []ParsedJob
	seen := make(map[string]struct{})

	// Strategi utama: struktur resmi email LinkedIn memakai data-test-id="job-card".
	cards := doc.Find(`[data-test-id="job-card"]`)
	if cards.Length() > 0 {
		cards.Each(func(_ int, card *goquery.Selection) {
			job, ok := p.parseJobCard(card)
			if !ok {
				return
			}
			if _, exists := seen[job.LinkedInJobID]; exists {
				return
			}
			seen[job.LinkedInJobID] = struct{}{}
			results = append(results, job)
		})
	} else {
		// Fallback untuk format HTML sederhana/alternatif tanpa atribut data-test-id="job-card".
		doc.Find("a[href]").Each(func(_ int, link *goquery.Selection) {
			if link.Find("table, a").Length() > 0 {
				return
			}
			href, exists := link.Attr("href")
			if !exists {
				return
			}

			jobID := extractLinkedInJobID(href)
			if jobID == "" {
				return
			}
			if _, ok := seen[jobID]; ok {
				return
			}

			title := normalizeSpace(link.Text())
			if title == "" || isGenericCTA(title) || isSimilarJobsHeader(title) {
				if p.logger != nil && title != "" {
					p.logger.Debug("melewati link non-lowongan di HTML email", "linkedin_job_id", jobID, "reason", "header_or_cta")
				}
				return
			}

			company, location := extractCompanyAndLocation(findCardContainer(link), title)
			if company == "" {
				if p.logger != nil {
					p.logger.Debug("melewati item lowongan karena nama perusahaan kosong", "linkedin_job_id", jobID, "title", title)
				}
				return
			}

			seen[jobID] = struct{}{}
			results = append(results, ParsedJob{
				LinkedInJobID: jobID,
				Title:         title,
				Company:       company,
				Location:      location,
			})
		})
	}

	if len(results) == 0 {
		return nil, errors.New("tidak ada lowongan valid yang ditemukan dalam email")
	}

	if p.logger != nil {
		p.logger.Debug("parsing HTML email selesai", "jobs_parsed", len(results), "card_nodes", cards.Length())
	}

	return results, nil
}

func (p *LinkedInAlertParser) parseJobCard(card *goquery.Selection) (ParsedJob, bool) {
	var jobID string
	var title string

	card.Find("a[href]").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		if link.Find("table, a").Length() > 0 {
			return true
		}
		href, exists := link.Attr("href")
		if !exists {
			return true
		}
		id := extractLinkedInJobID(href)
		if id == "" {
			return true
		}
		text := normalizeSpace(link.Text())
		if text == "" || isGenericCTA(text) || isSimilarJobsHeader(text) {
			return true
		}
		jobID = id
		title = text
		return false
	})

	if jobID == "" || title == "" {
		if p.logger != nil {
			p.logger.Debug("melewati job-card tanpa ID atau judul valid", "linkedin_job_id", jobID)
		}
		return ParsedJob{}, false
	}

	company, location := extractCompanyAndLocation(card, title)
	if company == "" {
		if p.logger != nil {
			p.logger.Debug("melewati job-card karena nama perusahaan kosong", "linkedin_job_id", jobID, "title", title)
		}
		return ParsedJob{}, false
	}

	return ParsedJob{
		LinkedInJobID: jobID,
		Title:         title,
		Company:       company,
		Location:      location,
	}, true
}

func extractLinkedInJobID(href string) string {
	matches := linkedinJobURLRegex.FindStringSubmatch(href)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}

func extractCompanyAndLocation(card *goquery.Selection, title string) (string, *string) {
	if card == nil || card.Length() == 0 {
		return "", nil
	}

	var lines []string
	card.Find("p, div, span, td").Each(func(_ int, el *goquery.Selection) {
		if el.Children().Length() > 0 {
			return
		}
		txt := normalizeSpace(el.Text())
		if txt == "" || strings.EqualFold(txt, title) || isGenericCTA(txt) || isNoiseLine(txt) {
			return
		}
		lines = appendUniqueLine(lines, txt)
	})

	if len(lines) == 0 {
		raw := normalizeSpace(card.Text())
		if idx := strings.Index(raw, title); idx >= 0 {
			raw = normalizeSpace(strings.TrimSpace(raw[idx+len(title):]))
		}
		if raw != "" && !isNoiseLine(raw) {
			lines = append(lines, raw)
		}
	}

	if len(lines) == 0 {
		return "", nil
	}

	company, loc := splitCompanyLocation(lines[0])
	if loc == nil && len(lines) > 1 {
		candidate := lines[1]
		if !isNoiseLine(candidate) && !isGenericCTA(candidate) {
			loc = &candidate
		}
	}

	return company, loc
}

func findCardContainer(link *goquery.Selection) *goquery.Selection {
	for _, selector := range []string{"tr", "li", "div", "td"} {
		parent := link.Closest(selector)
		if parent.Length() > 0 {
			if normalizeSpace(parent.Text()) != normalizeSpace(link.Text()) {
				return parent
			}
		}
	}
	parent := link.Parent()
	if parent.Length() > 0 {
		return parent
	}
	return nil
}

func splitCompanyLocation(line string) (string, *string) {
	for _, sep := range []string{"·", "•", "|"} {
		if strings.Contains(line, sep) {
			parts := strings.SplitN(line, sep, 2)
			company := normalizeSpace(parts[0])
			loc := normalizeSpace(parts[1])
			if loc != "" {
				return company, &loc
			}
			return company, nil
		}
	}
	return line, nil
}

func appendUniqueLine(lines []string, candidate string) []string {
	for _, existing := range lines {
		if strings.EqualFold(existing, candidate) {
			return lines
		}
	}
	return append(lines, candidate)
}

func normalizeSpace(s string) string {
	return strings.TrimSpace(whitespaceRegex.ReplaceAllString(s, " "))
}

func isGenericCTA(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	switch lower {
	case "apply", "apply now", "view job", "see job", "lihat pekerjaan", "lamar", "lamar sekarang", "easy apply":
		return true
	default:
		return false
	}
}

func isSimilarJobsHeader(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(lower, "pekerjaan yang serupa dengan ") ||
		strings.HasPrefix(lower, "jobs similar to ")
}

func isNoiseLine(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	noisePrefixes := []string{
		"actively recruiting",
		"aktif merekrut",
		"be an early applicant",
		"easy apply",
		"promoted",
		"dipromosikan",
		"jadilah pelamar pertama",
		"alumni",
		"koneksi",
	}
	for _, prefix := range noisePrefixes {
		if strings.HasPrefix(lower, prefix) || strings.Contains(lower, "hari yang lalu") || strings.Contains(lower, "days ago") {
			return true
		}
	}
	return false
}
