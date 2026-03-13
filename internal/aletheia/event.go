package aletheia

import "time"

type MisinformationEvent struct {
	ID               string
	Timestamp        time.Time
	Claim            string
	Platform         string
	Virality         int
	Verdict          string
	Confidence       int
	Reason           string
	SourcesChecked   []string
	Severity         string
	RiskScore        float64
	RiskLabel        string
	Hash             string
	PreviousHash     string
	ChainPosition    int
	CounterNarrative string
}
