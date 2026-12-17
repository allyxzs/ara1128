
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	lang := "en"
	var clean []string
	for _, a := range args {
		if strings.HasPrefix(a, "--lang=") {
			lang = strings.TrimPrefix(a, "--lang=")
		} else {
			clean = append(clean, a)
		}
	}
	cmd := ""
	if len(clean) > 0 {
		cmd = clean[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1128 1.0.0")
	case "demo":
		s, _ := planSupport(demoInput())
		fmt.Printf("ARA 1128 Breathing Support — demo (2026-12-17) [%s]\n%d pauses · %d min total · %d breaths/pause · %d breaths · environment %d/100\n",
			lang, s.PauseCount, s.TotalPauseMin, s.BreathsPerPause, s.TotalBreaths, s.EnvScore)
		for _, p := range s.Pauses {
			fmt.Printf("  %s  %d min  %d breaths\n", p.Time, p.Minutes, p.Breaths)
		}
	case "support":
		b, err := os.ReadFile(clean[1])
		if err != nil { panic(err) }
		var in SupportInput
		if err := json.Unmarshal(b, &in); err != nil { panic(err) }
		s, err := planSupport(in)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		out, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(clean) > 1 {
			os.WriteFile(clean[1], []byte(grafico()), 0644)
		} else {
			fmt.Print(grafico())
		}
	case "serve":
		fmt.Printf("ARA 1128 at http://127.0.0.1:%d/\n", porta)
		http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
	default:
		fmt.Println("Usage: ara1128 demo|support <file.json>|grafico [out.svg]|serve|--version [--lang=en|pt|es]")
		if cmd != "" { os.Exit(1) }
	}
}
