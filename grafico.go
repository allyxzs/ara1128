
package main

import "fmt"

func grafico() string {
	s, _ := planSupport(demoInput())
	bars := ""
	for i, p := range s.Pauses {
		h := p.Breaths * 11
		bars += fmt.Sprintf("<rect x=\"%d\" y=\"%d\" width=\"54\" height=\"%d\" rx=\"9\" fill=\"#c4b5fd\"/><text x=\"%d\" y=\"330\" text-anchor=\"middle\" fill=\"#e2e8f0\" font-family=\"sans-serif\" font-size=\"14\">%s</text>",
			50+i*82, 300-h, h, 77+i*82, p.Time)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"640\" height=\"370\" viewBox=\"0 0 640 370\"><rect width=\"640\" height=\"370\" rx=\"20\" fill=\"#140a24\"/><text x=\"36\" y=\"48\" fill=\"#f1f5f9\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\">ARA 1128 · breaths per pause</text>%s</svg>\n", bars)
}
