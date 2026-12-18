package main

import "fmt"

// Deterministic SVG chart: unit margin per demo item.
func graficoSVG() string {
	r := demo()
	top := 0.0
	for _, it := range r.Items {
		if it.Margin > top {
			top = it.Margin
		}
	}
	if top == 0 {
		top = 1
	}
	rows := ""
	for i, it := range r.Items {
		y := 84 + i*52
		bw := 400 * it.Margin / top
		if bw < 0 {
			bw = 0
		}
		rows += fmt.Sprintf("<text x=\"36\" y=\"%d\" fill=\"#c6d2e4\" font-size=\"16\">%s</text>"+
			"<rect x=\"190\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"8\" fill=\"#4ade80\"/>"+
			"<text x=\"%.1f\" y=\"%d\" fill=\"#e8edf5\" font-size=\"16\" font-weight=\"700\">%.2f</text>\n",
			y+22, it.Name, y, bw, 198+bw, y+22, it.Margin)
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 380\" role=\"img\" aria-label=\"unit margin per item\">\n" +
		"<rect width=\"760\" height=\"380\" rx=\"18\" fill=\"#0b0f17\"/>\n" +
		"<text x=\"36\" y=\"44\" fill=\"#e8edf5\" font-size=\"22\" font-weight=\"800\">ara1952 · unit margin (demo menu)</text>\n" +
		rows + "</svg>\n"
}
