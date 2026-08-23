package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"example.com/acoustic-observation-hub/internal/domain"
)

func Checksum(input domain.AddRecordingInput, observationID string) string {
	payload := strings.Join([]string{observationID, strings.TrimSpace(input.Site), strings.TrimSpace(input.Name), fmt.Sprint(input.DurationSeconds)}, "|")
	digest := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(digest[:])[:16]
}

func StableRecordingID(observationID, checksum string) string {
	prefix := observationID
	if len(prefix) > 12 {
		prefix = prefix[len(prefix)-12:]
	}
	return "rec-" + prefix + "-" + checksum[:8]
}

func DisplayName(recording domain.Recording) string {
	return strings.TrimSpace(recording.Site) + ": " + strings.TrimSpace(recording.Name)
}
