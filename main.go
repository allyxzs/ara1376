package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "ARA 1376 — Folklore Guide (demo, 2026-12-17)",
		"pt": "ARA 1376 — Guia de Folclore (demo, 2026-12-17)",
		"es": "ARA 1376 — Guía de Folclore (demo, 2026-12-17)"}
	fmt.Println(titles[lang])
	for i, it := range s.Items {
		fmt.Printf("%d. %-32s %-8s intensity %4.1f  %s\n", i+1, it.Name, it.Status, it.Score/10, it.Meta)
	}
	fmt.Printf("%d stops · total %.0f/%.0f min · fits budget %v · climax %s · %d warnings\n",
		s.Count, s.TotalMinute, s.Budget, s.Fits, s.Top, s.Flagged)
}
func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}
func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1376 1.0.0")
	case "demo":
		s, err := Route(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "route":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1376 route exemplo/dados.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req Request
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Route(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRequest())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | route <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
