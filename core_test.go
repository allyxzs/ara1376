package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoRoute(t *testing.T) {
	s, err := Route(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || s.TotalMinute != 60 || !s.Fits || s.Flagged != 1 {
		t.Fatalf("unexpected summary %+v", s)
	}
	if s.Top != "The River Serpent" || s.Items[2].Status != "climax" {
		t.Fatalf("climax wrong: %+v", s.Items[2])
	}
	if s.Items[0].Status != "opening" || s.Items[5].Status != "closing" {
		t.Fatal("phases wrong")
	}
}
func TestOverBudgetAndAge(t *testing.T) {
	req := DemoRequest()
	req.BudgetMinutes = 30
	s, _ := Route(req)
	if s.Fits || s.Flagged != 2 {
		t.Fatalf("expected over-budget warning, got %+v", s)
	}
}
func TestErrors(t *testing.T) {
	if _, err := Route(Request{}); err == nil {
		t.Fatal("empty should fail")
	}
	bad := DemoRequest()
	bad.Stories[0].Intensity = 11
	if _, err := Route(bad); err == nil {
		t.Fatal("intensity should fail")
	}
}
func TestExampleFile(t *testing.T) {
	raw, err := os.ReadFile("exemplo/dados.json")
	if err != nil {
		t.Fatal(err)
	}
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatal(err)
	}
	s, err := Route(req)
	if err != nil || s.Count != 6 {
		t.Fatalf("example: %v %+v", err, s)
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG(DemoRequest()) != ChartSVG(DemoRequest()) {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(ChartSVG(DemoRequest()), "The River Serpent") {
		t.Fatal("chart missing story")
	}
}
func keysOf(block string) []string {
	re := regexp.MustCompile(`"([a-z0-9_]+)":`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(block, -1) {
		out = append(out, m[1])
	}
	return out
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":{`, `"pt":{`, `"es":{`, "localStorage", "ara1376-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("missing %s", needle)
		}
	}
	en := strings.Split(strings.Split(pageHTML, `"en":{`)[1], `},"pt"`)[0]
	pt := strings.Split(strings.Split(pageHTML, `"pt":{`)[1], `},"es"`)[0]
	es := strings.Split(strings.Split(pageHTML, `"es":{`)[1], `}};`)[0]
	ke, kp, ks := keysOf(en), keysOf(pt), keysOf(es)
	if len(ke) < 15 || strings.Join(ke, ",") != strings.Join(kp, ",") ||
		strings.Join(ke, ",") != strings.Join(ks, ",") {
		t.Fatalf("i18n keys differ: %v %v %v", ke, kp, ks)
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
