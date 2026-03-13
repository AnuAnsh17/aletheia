package aletheia

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

type DetectionRecord struct {
	ID               string
	Claim            string
	Verdict          string
	Confidence       int
	RiskScore        float64
	RiskLabel        string
	SourcesChecked   []string
	CounterNarrative string
	Timestamp        time.Time
	Hash             string
	PreviousHash     string
	ChainPosition    int
	Platform         string
	Severity         string
}

type DetectionChain struct {
	records []DetectionRecord
	mutex   sync.Mutex
}

func NewDetectionChain() *DetectionChain {
	return &DetectionChain{
		records: make([]DetectionRecord, 0),
	}
}

func (c *DetectionChain) Append(event MisinformationEvent) DetectionRecord {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var previousHash string
	if len(c.records) > 0 {
		previousHash = c.records[len(c.records)-1].Hash
	}

	claimBytes := []byte(event.Claim)
	verdictBytes := []byte(event.Verdict)
	// Using RFC3339Nano for standard predictability but we should use standard string format or just JSON.
	timestampBytes := []byte(event.Timestamp.Format(time.RFC3339Nano))
	previousHashBytes := []byte(previousHash)

	hashInput := append(claimBytes, verdictBytes...)
	hashInput = append(hashInput, timestampBytes...)
	hashInput = append(hashInput, previousHashBytes...)

	hashBytes := sha256.Sum256(hashInput)
	hashString := hex.EncodeToString(hashBytes[:])

	record := DetectionRecord{
		ID:               event.ID,
		Claim:            event.Claim,
		Verdict:          event.Verdict,
		Confidence:       event.Confidence,
		RiskScore:        event.RiskScore,
		RiskLabel:        event.RiskLabel,
		SourcesChecked:   event.SourcesChecked,
		CounterNarrative: event.CounterNarrative,
		Timestamp:        event.Timestamp,
		Hash:             hashString,
		PreviousHash:     previousHash,
		ChainPosition:    len(c.records),
		Platform:         event.Platform,
		Severity:         event.Severity,
	}

	c.records = append(c.records, record)
	return record
}

func (c *DetectionChain) Verify() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for i, record := range c.records {
		var previousHash string
		if i > 0 {
			previousHash = c.records[i-1].Hash
		}
		if record.PreviousHash != previousHash {
			return false
		}

		claimBytes := []byte(record.Claim)
		verdictBytes := []byte(record.Verdict)
		timestampBytes := []byte(record.Timestamp.Format(time.RFC3339Nano))
		previousHashBytes := []byte(record.PreviousHash)

		hashInput := append(claimBytes, verdictBytes...)
		hashInput = append(hashInput, timestampBytes...)
		hashInput = append(hashInput, previousHashBytes...)

		hashBytes := sha256.Sum256(hashInput)
		hashString := hex.EncodeToString(hashBytes[:])

		if record.Hash != hashString {
			return false
		}
	}
	return true
}

func (c *DetectionChain) Export() []DetectionRecord {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	exported := make([]DetectionRecord, len(c.records))
	copy(exported, c.records)
	return exported
}
