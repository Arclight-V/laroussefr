package match

import (
	"github.com/yhat/scrape"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// id returns n's "id" attribute.
func id(n *html.Node) string {
	return scrape.Attr(n, "id")
}

// class returns n's "class" attribute.
func class(n *html.Node) string {
	return scrape.Attr(n, "class")
}

// IndicatifNode returns true if n is an item in the DÉFINITIONS sections.
func IndicatifNode(n *html.Node) bool {
	return n.DataAtom == atom.Section && id(n) == "indicatif" && n.FirstChild != nil
}

// SubjonctifNode returns true if n is an item in the DÉFINITIONS sections.
func SubjonctifNode(n *html.Node) bool {
	return n.DataAtom == atom.Section && id(n) == "subjonctif" && n.FirstChild != nil
}

// ConditionnelNode returns true if n is an item in the DÉFINITIONS sections.
func ConditionnelNode(n *html.Node) bool {
	return n.DataAtom == atom.Section && id(n) == "conditionnel" && n.FirstChild != nil
}

// ImperatifNode returns true if n is an item in the DÉFINITIONS sections.
func ImperatifNode(n *html.Node) bool {
	return n.DataAtom == atom.Section && id(n) == "imperatif" && n.FirstChild != nil
}

// InfinitifNode returns true if n is an item in the DÉFINITIONS sections.
func InfinitifNode(n *html.Node) bool {
	return n.DataAtom == atom.Section && id(n) == "infinitif" && n.FirstChild != nil
}

// ParticipeNode returns true if n is an item in the DÉFINITIONS sections.
func ParticipeNode(n *html.Node) bool {
	return n.DataAtom == atom.Section && id(n) == "participe" && n.FirstChild != nil
}

func ColMD6Node(n *html.Node) bool {
	return n.DataAtom == atom.Article && class(n) == "col-md-6" && n.FirstChild != nil
}
