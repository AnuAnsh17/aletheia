package main

import (
	"dcl/internal/aletheia"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	// 1. Parse flags
	var sandbox bool
	var demo bool
	var geminiKey string
	var web bool
	var port int

	flag.BoolVar(&sandbox, "sandbox", false, "use pre-defined scenarios")
	flag.BoolVar(&demo, "demo", false, "print evidence boxes, no DB writes")
	flag.StringVar(&geminiKey, "gemini-key", "", "override GEMINI_API_KEY env var")
	flag.BoolVar(&web, "web", false, "start dashboard on localhost")
	flag.IntVar(&port, "port", 8080, "dashboard port")

	flag.Parse()

	// 2. If --gemini-key provided, set GEMINI_API_KEY env var
	if geminiKey != "" {
		err := os.Setenv("GEMINI_API_KEY", geminiKey)
		if err != nil {
			fmt.Printf("Error setting GEMINI_API_KEY: %v\n", err)
		}
	}

	// Print exact banner
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("  ALETHEIA — Real-Time Truth Engine")
	fmt.Println("  Sandbox: Indian Social Media Feed")
	fmt.Println("  Agentic AI Misinformation Defense")
	fmt.Println("═══════════════════════════════════════════")

	// 3. Create DetectionChain
	chain := aletheia.NewDetectionChain()

	// 4. Create Handler
	handler := aletheia.NewHandler(chain, demo)

	// 5. Create Watcher
	watcher := aletheia.NewWatcher(handler)

	// 6. Call watcher.Start() in goroutine
	watcher.Start()

	// 7. If --sandbox flag
	if sandbox {
		totalScenarios := len(aletheia.Scenarios)
		for i, scenario := range aletheia.Scenarios {
			// Ensure timestamp is properly initialized for chain logic
			scenario.Timestamp = time.Now().UTC()
			
			claimTrunc := scenario.Claim
			if len(claimTrunc) > 40 {
				claimTrunc = claimTrunc[:40]
			}
			
			// Print: [N/8] Emitting: [ID] — [Claim truncated to 40 chars]
			fmt.Printf("[%d/%d] Emitting: %s — %s\n", i+1, totalScenarios, scenario.ID, claimTrunc)
			
			watcher.Emit(scenario)
			
			// Sleep 2 seconds between each emission
			time.Sleep(2 * time.Second)
		}
	}

	// 8. After all scenarios emitted, sleep 5 seconds to allow processing to complete
	if sandbox {
		time.Sleep(5 * time.Second)
		
		// 9. Print completion banner
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("  All scenarios emitted. Agent processing.")
		fmt.Println("═══════════════════════════════════════════")
	}

	// 10. If --web flag: start server on --port (dummy implementation for now until instructed)
	if web {
		fmt.Printf("Starting dashboard on port %d...\n", port)
		// Usually http.ListenAndServe would go here.
	}

	// 11. Block forever with select{}
	select {}
}
