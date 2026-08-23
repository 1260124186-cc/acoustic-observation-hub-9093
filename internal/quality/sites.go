package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"math"
	"sort"
	"strings"
)

func ComputeSites(recordings []domain.Recording) SiteStats {
	counts := map[string]int{}
	for _, recording := range recordings {
		site := strings.ToLower(strings.TrimSpace(recording.Site))
		if site != "" {
			counts[site]++
		}
	}
	stats := SiteStats{Counts: counts, Unique: len(counts)}
	total := 0
	for site, count := range counts {
		total += count
		if count > counts[stats.Dominant] {
			stats.Dominant = site
		}
	}
	if total > 0 {
		stats.Dominance = math.Round(float64(counts[stats.Dominant])/float64(total)*100) / 100
	}
	return stats
}
func SiteBalance(stats SiteStats) float64 {
	if stats.Unique == 0 {
		return 0
	}
	if stats.Unique == 1 {
		return 0.45
	}
	return math.Round((1-stats.Dominance+1/float64(stats.Unique))*100) / 100
}
func SiteScore(stats SiteStats) float64 {
	score := SiteBalance(stats)
	if stats.Unique >= 3 {
		score += 0.1
	}
	if score > 1 {
		score = 1
	}
	return math.Round(score*100) / 100
}
func OrderedSites(stats SiteStats) []string {
	sites := make([]string, 0, len(stats.Counts))
	for site := range stats.Counts {
		sites = append(sites, site)
	}
	sort.Strings(sites)
	return sites
}
func SiteNote(stats SiteStats) string {
	if stats.Unique == 0 {
		return "no capture sites were supplied"
	}
	if stats.Unique == 1 {
		return "all recordings originate from one site"
	}
	if stats.Dominance > 0.8 {
		return "one capture site dominates the sample"
	}
	return "recordings cover multiple capture sites"
}
func HasSite(stats SiteStats, site string) bool {
	_, ok := stats.Counts[strings.ToLower(strings.TrimSpace(site))]
	return ok
}
func SiteTotal(stats SiteStats) int {
	total := 0
	for _, count := range stats.Counts {
		total += count
	}
	return total
}
