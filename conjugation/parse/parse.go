package parse

import (
	"github.com/Arclight-V/laroussefr"
	"github.com/Arclight-V/laroussefr/conjugation/match"
	"github.com/yhat/scrape"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func ConjNode(n *html.Node) (map[string][]string, error) {

	colMD6Nodes := scrape.FindAll(n, match.ColMD6Node)
	out := make(map[string][]string, len(colMD6Nodes))

	for _, colMd6Node := range colMD6Nodes {
		h3Node, ok := scrape.Find(colMd6Node, func(node *html.Node) bool {
			return node.DataAtom == atom.H3
		})
		if !ok {
			return nil, laroussefr.NewError("IndicatifNode", "", "no h3 node")
		}
		tense := scrape.Text(h3Node)

		liNodes := scrape.FindAll(colMd6Node, func(n *html.Node) bool {
			return n.DataAtom == atom.Li
		})
		conjgs := make([]string, 0, len(liNodes))
		for _, liNode := range liNodes {
			conjgs = append(conjgs, scrape.Text(liNode))
		}

		out[tense] = conjgs
	}

	return out, nil
}
