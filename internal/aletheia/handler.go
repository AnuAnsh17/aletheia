package aletheia

import (
	"fmt"
	"strings"
)

type Handler struct {
	chain    *DetectionChain
	demoMode bool
}

func NewHandler(chain *DetectionChain, demo bool) *Handler {
	return &Handler{
		chain:    chain,
		demoMode: demo,
	}
}

func (h *Handler) Handle(event MisinformationEvent) {
	if event.Verdict == "FALSE" || event.Verdict == "MISLEADING" {
		record := h.chain.Append(event)
		h.printEvidenceBox(record)
	} else if event.Verdict == "TRUE" {
		fmt.Printf("[✓] %s — COMPLIANT — No action required\n", event.ID)
	} else if event.Verdict == "UNVERIFIABLE" {
		h.chain.Append(event)
		fmt.Printf("[?] %s — FLAGGED FOR REVIEW\n", event.ID)
	}
}

func (h *Handler) printEvidenceBox(record DetectionRecord) {
	counterTrunc := record.CounterNarrative
	if len(counterTrunc) > 45 {
		counterTrunc = counterTrunc[:45]
	}

	hashPrefix := record.Hash
	if len(hashPrefix) > 16 {
		hashPrefix = hashPrefix[:16]
	}

	sourcesStr := strings.Join(record.SourcesChecked, ", ")

	// Ensure right border alignment: 38 inner chars
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║  ALETHEIA DETECTION                                  ║")
	fmt.Printf("║  Claim ID   : %-38s ║\n", record.ID)
	fmt.Printf("║  Verdict    : %-38s ║\n", record.Verdict)
	fmt.Printf("║  Confidence : %-38s ║\n", fmt.Sprintf("%d%%", record.Confidence))
	fmt.Printf("║  Risk Score : %-38s ║\n", fmt.Sprintf("%.2f — %s", record.RiskScore, record.RiskLabel))
	fmt.Printf("║  Platform   : %-38s ║\n", record.Platform)

	// Since truncation logic requires width 38, we truncate variables if too long
	if len(sourcesStr) > 38 {
		sourcesStr = sourcesStr[:35] + "..."
	}
	fmt.Printf("║  Sources    : %-38s ║\n", sourcesStr)

	// CounterTrunc may be up to 45 chars long
	// Let's pad it out or draw strictly
	counterLine := fmt.Sprintf("║  Counter    : %s", counterTrunc)
	padLen := 55 - len(counterLine) // 55 inner chars before final border char
	if padLen < 0 {
		padLen = 0
	}
	fmt.Printf("%s%s║\n", counterLine, strings.Repeat(" ", padLen))

	fmt.Printf("║  Hash       : %-38s ║\n", "sha256:"+hashPrefix)
	fmt.Println("║  Status     : CRYPTOGRAPHIC PROOF GENERATED ✓        ║")
	fmt.Println("╚══════════════════════════════════════════════════════╝")
}
