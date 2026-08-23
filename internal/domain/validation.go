package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

func ValidateCreateObservation(input CreateObservationInput) error {
	if len(strings.TrimSpace(input.Region)) < 3 {
		return errors.New("region must contain at least three characters")
	}
	if _, err := time.Parse("2006-01-02", input.SampleDate); err != nil {
		return fmt.Errorf("sample_date must use YYYY-MM-DD: %w", err)
	}
	if len(input.Tags) == 0 {
		return errors.New("at least one habitat tag is required")
	}
	for _, tag := range input.Tags {
		if len(strings.TrimSpace(tag)) < 2 {
			return errors.New("habitat tags must be meaningful")
		}
	}
	return nil
}

func ValidateRecording(input AddRecordingInput) error {
	if len(strings.TrimSpace(input.Name)) < 3 {
		return errors.New("recording name must contain at least three characters")
	}
	if len(strings.TrimSpace(input.Site)) < 2 {
		return errors.New("recording site must contain at least two characters")
	}
	if input.DurationSeconds <= 0 || input.DurationSeconds > 24*60*60 {
		return errors.New("duration_seconds must be between 1 and 86400")
	}
	return nil
}

func NormalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		value := strings.ToLower(strings.TrimSpace(tag))
		if _, ok := seen[value]; value != "" && !ok {
			seen[value] = struct{}{}
			out = append(out, value)
		}
	}
	return out
}

func ValidateObservationID(id string) error {
	if !strings.HasPrefix(id, "obs-") || len(id) < 10 {
		return errors.New("invalid observation id")
	}
	return nil
}
