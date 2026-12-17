package main

import "fmt"

func ChartSVG(req Request) string {
	s, _ := Route(req)
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 420\" font-family=\"sans-serif\">\n" +
		"<rect width=\"900\" height=\"420\" fill=\"#160a02\"/>\n" +
		"<text x=\"40\" y=\"48\" font-size=\"26\" font-weight=\"bold\" fill=\"#fff7ed\">ARA 1376 — Folklore Guide · intensity</text>\n"
	for i, it := range s.Items {
		y := 84 + i*52
		w := int(it.Score * 5.2)
		out += fmt.Sprintf("<text x=\"40\" y=\"%d\" font-size=\"16\" fill=\"#e7c9a9\">%s</text>\n", y+18, it.Name)
		out += fmt.Sprintf("<rect x=\"330\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"12\" fill=\"#fb923c\"/>\n", y, w)
		out += fmt.Sprintf("<text x=\"%d\" y=\"%d\" font-size=\"16\" fill=\"#fff7ed\">%.1f</text>\n", 342+w, y+18, it.Score)
	}
	return out + "</svg>\n"
}
