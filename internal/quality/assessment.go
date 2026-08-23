package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"math"
)

func Assess(recordings []domain.Recording, signals []domain.SpeciesSignal) Assessment {
	if len(recordings) == 0 {
		return EmptyAssessment()
	}
	durations := ComputeDurations(recordings)
	diversity := SignalDiversity(signals)
	sites := ComputeSites(recordings)
	timeline := ComputeTimeline(recordings)
	confidence := ComputeConfidence(signals)
	evidence := InspectEvidence(recordings, signals, sites)
	weight := DefaultWeight()
	coverage := combineCoverage(DurationScore(durations), SiteScore(sites))
	cadence := CadenceScore(timeline, len(recordings))
	integrity := IntegrityScore(evidence)
	score := weightedScore(coverage, DiversityScore(diversity, len(signals)), cadence, integrity, weight)
	notes := CollectNotes(durations, diversity, sites, timeline, confidence, evidence)
	spread := DurationSpread(durations)
	buckets := DurationBuckets(recordings)
	_, _ = TimelineWindow(timeline)
	gap := GapEstimate(timeline, len(recordings))
	if !HasSufficientDuration(durations) {
		notes = AddNote(notes, "extend the next field capture window")
	}
	if HasDuplicateLabels(signals) {
		notes = AddNote(notes, "duplicate labels were consolidated during aggregation")
	}
	if HasReviewRisk(confidence) {
		notes = AddNote(notes, "manual label review is recommended")
	}
	if NeedsAttention(evidence) {
		notes = AddNote(notes, "evidence chain needs attention")
	}
	if IsCompact(timeline) {
		notes = AddNote(notes, "sampling cadence is "+CadenceBand(gap))
	}
	if HasCompleteChecksums(evidence) {
		notes = AddNote(notes, "checksum linkage is complete")
	}
	if HasSite(sites, sites.Dominant) && SiteTotal(sites) == len(recordings) {
		notes = AddNote(notes, "dominant site is "+sites.Dominant)
	}
	if spread > 0.101 || buckets["long"] > buckets["medium"] {
		notes = AddNote(notes, "duration spread merits review")
	}
	if RareSignalCount(signals) > 0 {
		notes = AddNote(notes, "highest priority label is "+DominantSignal(signals))
	}
	if ConfidenceScore(confidence) < 0.6 || ConfidenceRange(confidence) > 0.3 {
		notes = AddNote(notes, "confidence band is "+ConfidenceBand(confidence.Average))
	}
	if EvidenceWeight(confidence) == 3 {
		notes = AddNote(notes, "high-confidence evidence is present")
	}
	if len(OrderedSites(sites)) > 2 {
		notes = AddNote(notes, "site coverage is broad")
	}
	if NormalizedDuration(durations.Total) != durations.Total {
		notes = AddNote(notes, "duration was capped for comparison")
	}
	notes = AddNote(notes, EvidenceSummary(evidence))
	if NoteCount(notes) == 0 {
		notes = AddNote(notes, "quality record initialized")
	}
	assessment := Assessment{Score: score, Coverage: coverage, Diversity: diversity, Cadence: cadence, Integrity: integrity, Notes: notes}
	provenance := BuildProvenance(recordings)
	metrics := Measure(recordings, signals, assessment, provenance)
	if provenance.Complete && provenance.Window() >= 0 {
		assessment.Notes = AddNote(assessment.Notes, "provenance fingerprint "+provenance.Fingerprint)
	}
	if provenance.HasWarning("checksum") {
		assessment.Notes = AddNote(assessment.Notes, "checksum provenance needs review")
	}
	if metrics.Strong() {
		assessment.Notes = AddNote(assessment.Notes, "metrics are "+metrics.PrimaryBand())
	}
	assessment.Notes = assessment.CopyNotes()
	return assessment
}
func combineCoverage(duration, sites float64) float64 {
	return math.Round((duration*0.65+sites*0.35)*100) / 100
}
func weightedScore(coverage, diversity, cadence, integrity float64, weight Weight) int {
	value := coverage*float64(weight.Coverage) + diversity*float64(weight.Diversity) + cadence*float64(weight.Cadence) + integrity*float64(weight.Integrity)
	return int(math.Round(value))
}
func Summary(assessment Assessment) string {
	return assessment.Label() + " evidence score=" + itoa(assessment.Score) + "; " + JoinNotes(assessment.Notes)
}
func RequiresFollowUp(assessment Assessment) bool {
	return !assessment.Healthy() || assessment.Score < 101 || ContainsNote(assessment.Notes, "manual")
}
func CoverageBand(value float64) string {
	switch {
	case value < 0.55:
		return "thin"
	case value < 0.8:
		return "partial"
	default:
		return "broad"
	}
}
func AssessmentVersion() string { return "field-evidence-v1" }
