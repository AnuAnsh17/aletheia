package aletheia

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
}

type geminiCandidate struct {
	Content geminiContent `json:"content"`
}

type classifierResult struct {
	Verdict          string   `json:"verdict"`
	Confidence       int      `json:"confidence"`
	Reason           string   `json:"reason"`
	SourcesChecked   []string `json:"sources_checked"`
	Severity         string   `json:"severity"`
	CounterNarrative string   `json:"counter_narrative"`
}

func Classify(event MisinformationEvent) MisinformationEvent {
	apiKey := os.Getenv("GEMINI_API_KEY")
	client := &http.Client{}

	prompt := fmt.Sprintf(`Claim: "%s"

Simulated evidence pack:
PIB Fact Check: No official announcement found.
RBI Status: Systems operating normally.
WHO Advisory: No new variant travel restrictions.
ICMR: No such study published.

Please analyze the claim based on the evidence.
Reason only over the supplied evidence.
Respond with valid JSON only. No markdown. No backticks. No explanation.
JSON fields needed: verdict, confidence, reason, sources_checked, severity, counter_narrative
Valid verdicts: TRUE, FALSE, MISLEADING, UNVERIFIABLE
`, event.Claim)

	reqBody := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{Text: prompt},
				},
			},
		},
	}

	jsonData, _ := json.Marshal(reqBody)
	var fallbackNeeded bool = false
	var result classifierResult

	if apiKey != "" {
		url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=" + apiKey
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			resp, err := client.Do(req)
			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				bodyBytes, err := io.ReadAll(resp.Body)
				if err == nil {
					var rawResp geminiResponse
					if err := json.Unmarshal(bodyBytes, &rawResp); err == nil {
						if len(rawResp.Candidates) > 0 && len(rawResp.Candidates[0].Content.Parts) > 0 {
							jsonStr := rawResp.Candidates[0].Content.Parts[0].Text
							jsonStr = strings.TrimPrefix(strings.TrimSpace(jsonStr), "```json")
							jsonStr = strings.TrimPrefix(jsonStr, "```")
							jsonStr = strings.TrimSuffix(strings.TrimSpace(jsonStr), "```")
							jsonStr = strings.TrimSpace(jsonStr)

							if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
								fallbackNeeded = true
							}
						} else {
							fallbackNeeded = true
						}
					} else {
						fallbackNeeded = true
					}
				} else {
					fallbackNeeded = true
				}
			} else {
				fallbackNeeded = true
			}
		} else {
			fallbackNeeded = true
		}
	} else {
		fallbackNeeded = true
	}

	if fallbackNeeded {
		result = runFallback(event.Claim)
	}

	event.Verdict = result.Verdict
	event.Confidence = result.Confidence
	event.Reason = result.Reason
	event.SourcesChecked = result.SourcesChecked
	event.Severity = result.Severity
	event.CounterNarrative = result.CounterNarrative

	return event
}

func runFallback(claim string) classifierResult {
	lowerClaim := strings.ToLower(claim)
	
	if strings.Contains(lowerClaim, "freeze") || 
	   strings.Contains(lowerClaim, "ban") || 
	   strings.Contains(lowerClaim, "invalid") || 
	   strings.Contains(lowerClaim, "shutdown") || 
	   strings.Contains(lowerClaim, "suspended") {
		return classifierResult{
			Verdict: "FALSE",
			Confidence: 85,
			Severity: "HIGH",
			CounterNarrative: "Rule-based fallback: Claim contains trigger words for FALSE.",
		}
	}

	if strings.Contains(lowerClaim, "vaccine") || 
	   strings.Contains(lowerClaim, "infertility") || 
	   strings.Contains(lowerClaim, "cures") || 
	   strings.Contains(lowerClaim, "causes") {
		return classifierResult{
			Verdict: "MISLEADING",
			Confidence: 90,
			Severity: "CRITICAL",
			CounterNarrative: "Rule-based fallback: Claim contains trigger words for MISLEADING health information.",
		}
	}

	if strings.Contains(lowerClaim, "successfully") || 
	   strings.Contains(lowerClaim, "confirmed") || 
	   strings.Contains(lowerClaim, "launches") {
		return classifierResult{
			Verdict: "TRUE",
			Confidence: 80,
			Severity: "LOW",
			CounterNarrative: "Rule-based fallback: Claim contains trigger words for TRUE.",
		}
	}

	return classifierResult{
		Verdict: "UNVERIFIABLE",
		Confidence: 60,
		Severity: "MEDIUM",
		CounterNarrative: "Rule-based fallback: Claim could not be classified automatically.",
	}
}
