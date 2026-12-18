package main

import (
	"fmt"
	"strings"
)

func GraficoSVG() string {
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 420\">\n")
	b.WriteString("<rect width=\"900\" height=\"420\" fill=\"#0a0a0f\"/>\n")
	b.WriteString("<text x=\"40\" y=\"44\" fill=\"#f4f4f5\" font-family=\"sans-serif\" font-size=\"24\">Solar Wind Monitor — demo speed (km/s) and Kp</text>\n")
	for i, r := range DemoReadings {
		x := 90 + i*190
		h := r.SpeedKms * 0.42
		y := 350 - h
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%.1f\" width=\"90\" height=\"%.1f\" rx=\"10\" fill=\"#fde047\" opacity=\"0.9\"/>\n", x, y, h)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"378\" fill=\"#d4d4d8\" font-family=\"sans-serif\" font-size=\"16\">reading %d</text>\n", x, i+1)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%.1f\" fill=\"#fef9c3\" font-family=\"sans-serif\" font-size=\"16\">%.0f km/s · Kp %.0f</text>\n", x, y-12, r.SpeedKms, r.Kp)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
