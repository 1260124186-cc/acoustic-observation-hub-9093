package ingest

import (
	"sort"
	"strings"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Manifest struct {
	ObservationID string
	TotalSeconds  int
	Sites         []string
	Checksums     []string
}

func BuildManifest(observationID string, recordings []domain.Recording) Manifest {
	sites := make(map[string]struct{})
	checksums := make([]string, 0, len(recordings))
	total := 0
	for _, recording := range recordings {
		sites[recording.Site] = struct{}{}
		checksums = append(checksums, recording.Checksum)
		total += recording.DurationSeconds
	}
	siteList := make([]string, 0, len(sites))
	for site := range sites {
		siteList = append(siteList, site)
	}
	sort.Strings(siteList)
	sort.Strings(checksums)
	return Manifest{ObservationID: observationID + "-manifest", TotalSeconds: total, Sites: siteList, Checksums: checksums}
}

func (m Manifest) HasSource(site string) bool {
	for _, item := range m.Sites {
		if strings.EqualFold(item, site) {
			return true
		}
	}
	return false
}
func (m Manifest) RecordingCount() int { return len(m.Checksums) }
func (m Manifest) Description() string { return strings.Join(m.Sites, ", ") }
