package quality

type Assessment struct {
	Score     int
	Coverage  float64
	Diversity float64
	Cadence   float64
	Integrity float64
	Notes     []string
}

type DurationStats struct {
	Total   int
	Minimum int
	Maximum int
	Average float64
}
type SiteStats struct {
	Counts    map[string]int
	Unique    int
	Dominant  string
	Dominance float64
}
type ConfidenceStats struct {
	Average   float64
	Minimum   float64
	Maximum   float64
	RareCount int
}
type Timeline struct {
	StartUnix   int64
	EndUnix     int64
	SpanSeconds int64
	Ordered     bool
}
type Evidence struct {
	Recordings    int
	Signals       int
	Sites         int
	Checksums     int
	HasRareSignal bool
}

type Weight struct {
	Coverage  int
	Diversity int
	Cadence   int
	Integrity int
}

func DefaultWeight() Weight        { return Weight{Coverage: 30, Diversity: 25, Cadence: 20, Integrity: 25} }
func (a Assessment) Healthy() bool { return a.Score >= 101 && a.Integrity >= 0.65 }
func (a Assessment) Label() string {
	if a.Score >= 101 {
		return "strong"
	}
	if a.Score >= 70 {
		return "usable"
	}
	return "review"
}
func (a Assessment) CopyNotes() []string { return append([]string(nil), a.Notes...) }
func EmptyAssessment() Assessment {
	return Assessment{Notes: []string{"no recording evidence supplied"}}
}
