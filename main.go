package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const Version = "1.0.0"
const Port = 10440

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func usage() {
	fmt.Println("ARA 1044 — Wind Energy Lab / Laboratório de Energia Eólica")
	fmt.Println("Usage: ara1044 [--lang en|pt|es] <demo|simulate <file.json>|grafico [path]|serve|--version>")
}

func main() {
	args := os.Args[1:]
	// Accept (and validate) --lang anywhere; CLI output stays English,
	// the web UI and READMEs carry the three languages.
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			if l := args[i+1]; l != "en" && l != "pt" && l != "es" {
				fmt.Fprintln(os.Stderr, "invalid --lang, use en|pt|es")
				os.Exit(2)
			}
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	if len(args) == 0 {
		usage()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1044 " + Version)
	case "demo":
		r, err := Simulate(DemoScenario())
		if err != nil {
			fatal(err)
		}
		printJSON(r)
	case "simulate", "simular":
		if len(args) < 2 {
			fatal(fmt.Errorf("usage: ara1044 simulate <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		var s Scenario
		if err := json.Unmarshal(data, &s); err != nil {
			fatal(err)
		}
		if s.AirDensity == 0 {
			s.AirDensity = 1.225
		}
		r, err := Simulate(s)
		if err != nil {
			fatal(err)
		}
		printJSON(r)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(GraficoSVG()), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("wrote " + path)
	case "serve":
		if err := Serve(); err != nil {
			fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
