package quality

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Provenance struct {
	Fingerprint  string
	CaptureSites []string
	RecordingIDs []string
	FirstCapture time.Time
	LastCapture  time.Time
	Complete     bool
	Warnings     []string
}

func BuildProvenance(recordings []domain.Recording) Provenance {
	if len(recordings) == 0 {
		return Provenance{Warnings: []string{"no recording provenance is available"}}
	}
	ordered := orderedRecordings(recordings)
	ids := recordingIDs(ordered)
	sites := captureSites(ordered)
	warnings := provenanceWarnings(ordered, sites)
	first, last := captureBounds(ordered)
	fingerprint := fingerprintFor(ordered, sites)
	complete := hasCompleteProvenance(ordered, sites, fingerprint)
	if !complete {
		warnings = appendWarning(warnings, "provenance fields are incomplete")
	}
	return Provenance{
		Fingerprint:  fingerprint,
		CaptureSites: sites,
		RecordingIDs: ids,
		FirstCapture: first,
		LastCapture:  last,
		Complete:     complete,
		Warnings:     uniqueWarnings(warnings),
	}
}

func orderedRecordings(recordings []domain.Recording) []domain.Recording {
	ordered := append([]domain.Recording(nil), recordings...)
	sort.Slice(ordered, func(left, right int) bool {
		if ordered[left].CapturedAt.Equal(ordered[right].CapturedAt) {
			return ordered[left].ID < ordered[right].ID
		}
		return ordered[left].CapturedAt.Before(ordered[right].CapturedAt)
	})
	return ordered
}

func recordingIDs(recordings []domain.Recording) []string {
	ids := make([]string, 0, len(recordings))
	for _, recording := range recordings {
		ids = append(ids, recording.ID)
	}
	return ids
}

func captureSites(recordings []domain.Recording) []string {
	set := make(map[string]struct{}, len(recordings))
	for _, recording := range recordings {
		site := strings.ToLower(strings.TrimSpace(recording.Site))
		if site != "" {
			set[site] = struct{}{}
		}
	}
	sites := make([]string, 0, len(set))
	for site := range set {
		sites = append(sites, site)
	}
	sort.Strings(sites)
	return sites
}

func captureBounds(recordings []domain.Recording) (time.Time, time.Time) {
	if len(recordings) == 0 {
		return time.Time{}, time.Time{}
	}
	first := recordings[0].CapturedAt
	last := recordings[len(recordings)-1].CapturedAt
	return first, last
}

func fingerprintFor(recordings []domain.Recording, sites []string) string {
	parts := make([]string, 0, len(recordings)+len(sites)+1)
	parts = append(parts, strings.Join(sites, ","))
	for _, recording := range recordings {
		parts = append(parts, strings.Join([]string{
			recording.ID,
			recording.Checksum,
			recording.CapturedAt.UTC().Format(time.RFC3339Nano),
		}, ":"))
	}
	digest := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(digest[:])[:20]
}

func provenanceWarnings(recordings []domain.Recording, sites []string) []string {
	warnings := make([]string, 0)
	if len(sites) == 0 {
		warnings = append(warnings, "no normalized capture site was provided")
	}
	seenIDs := make(map[string]bool, len(recordings))
	seenChecksums := make(map[string]bool, len(recordings))
	for _, recording := range recordings {
		if strings.TrimSpace(recording.ID) == "" {
			warnings = append(warnings, "a recording has no identifier")
		}
		if seenIDs[recording.ID] {
			warnings = append(warnings, "a recording identifier is repeated")
		}
		seenIDs[recording.ID] = true
		if strings.TrimSpace(recording.Checksum) == "" {
			warnings = append(warnings, "a recording has no checksum")
		}
		if seenChecksums[recording.Checksum] && recording.Checksum != "" {
			warnings = append(warnings, "a checksum is shared by multiple recordings")
		}
		seenChecksums[recording.Checksum] = true
		if recording.CapturedAt.IsZero() {
			warnings = append(warnings, "a recording has no capture time")
		}
	}
	return warnings
}

func hasCompleteProvenance(recordings []domain.Recording, sites []string, fingerprint string) bool {
	if len(recordings) == 0 || len(sites) == 0 || fingerprint == "" {
		return false
	}
	for _, recording := range recordings {
		if recording.ID == "" || recording.Checksum == "" || recording.CapturedAt.IsZero() {
			return false
		}
	}
	return true
}

func appendWarning(warnings []string, warning string) []string {
	if strings.TrimSpace(warning) == "" {
		return warnings
	}
	return append(warnings, warning)
}

func uniqueWarnings(warnings []string) []string {
	seen := make(map[string]bool, len(warnings))
	out := make([]string, 0, len(warnings))
	for _, warning := range warnings {
		warning = strings.TrimSpace(warning)
		if warning != "" && !seen[warning] {
			seen[warning] = true
			out = append(out, warning)
		}
	}
	sort.Strings(out)
	return out
}

func (p Provenance) Window() time.Duration {
	if p.FirstCapture.IsZero() || p.LastCapture.IsZero() {
		return 0
	}
	return p.LastCapture.Sub(p.FirstCapture)
}

func (p Provenance) HasWarning(phrase string) bool {
	needle := strings.ToLower(strings.TrimSpace(phrase))
	if needle == "" {
		return false
	}
	return strings.Contains(strings.ToLower(strings.Join(p.Warnings, " | ")), needle)
}
