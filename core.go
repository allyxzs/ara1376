package main

import (
	"errors"
	"fmt"
	"math"
)

type Story struct {
	Title     string  `json:"title"`
	Region    string  `json:"region"`
	Minutes   float64 `json:"minutes"`
	MinAge    float64 `json:"min_age"`
	Intensity float64 `json:"intensity"`
}
type Request struct {
	AudienceAge   float64 `json:"audience_age"`
	BudgetMinutes float64 `json:"budget_minutes"`
	Stories       []Story `json:"stories"`
}
type Item struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Status string  `json:"status"`
	Meta   string  `json:"meta"`
}
type Summary struct {
	Count       int     `json:"count"`
	MeanScore   float64 `json:"mean_score"` // total minutes, for the KPI card
	Top         string  `json:"top"`
	Flagged     int     `json:"flagged"`
	TotalMinute float64 `json:"total_minutes"`
	Budget      float64 `json:"budget_minutes"`
	Fits        bool    `json:"fits_budget"`
	Items       []Item  `json:"items"`
}

func DemoRequest() Request {
	return Request{AudienceAge: 10, BudgetMinutes: 60, Stories: []Story{
		{"The Firefly Lantern", "Atlantic Forest", 8, 5, 4},
		{"Saci's Whirlwind", "Southeast", 10, 7, 6},
		{"The River Serpent", "Amazon Basin", 14, 9, 9},
		{"The Headless Mule at Midnight", "Southeast", 12, 12, 8},
		{"The Talking Drum", "Northeast", 9, 6, 5},
		{"Stars That Came Down", "South", 7, 5, 3},
	}}
}

func Phase(i, n, climax int) string {
	switch {
	case i == climax:
		return "climax"
	case i == 0:
		return "opening"
	case i == n-1:
		return "closing"
	default:
		return "middle"
	}
}

func Route(req Request) (Summary, error) {
	if len(req.Stories) == 0 {
		return Summary{}, errors.New("no stories")
	}
	climax := 0
	for i, s := range req.Stories {
		if s.Title == "" || s.Minutes <= 0 {
			return Summary{}, errors.New("story needs title and minutes > 0")
		}
		if s.Intensity < 1 || s.Intensity > 10 {
			return Summary{}, errors.New("intensity out of 1..10")
		}
		if s.Intensity > req.Stories[climax].Intensity {
			climax = i
		}
	}
	var total float64
	flagged := 0
	items := make([]Item, 0, len(req.Stories))
	for i, s := range req.Stories {
		total += s.Minutes
		warn := ""
		if req.AudienceAge > 0 && s.MinAge > req.AudienceAge {
			flagged++
			warn = " · age warning"
		}
		items = append(items, Item{Name: s.Title, Score: math.Round(s.Intensity*10*10) / 10,
			Status: Phase(i, len(req.Stories), climax),
			Meta:   fmt.Sprintf("%s · %.0f min · age %.0f+%s", s.Region, s.Minutes, s.MinAge, warn)})
	}
	fits := req.BudgetMinutes <= 0 || total <= req.BudgetMinutes
	if !fits {
		flagged++
	}
	return Summary{Count: len(items), MeanScore: total, Top: req.Stories[climax].Title,
		Flagged: flagged, TotalMinute: total, Budget: req.BudgetMinutes, Fits: fits, Items: items}, nil
}
