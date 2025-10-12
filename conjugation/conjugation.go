package conjugation

import (
	"fmt"
	"github.com/Arclight-V/laroussefr"
	"github.com/Arclight-V/laroussefr/conjugation/match"
	"github.com/Arclight-V/laroussefr/conjugation/parse"
	"github.com/Arclight-V/laroussefr/scrapeutil"
	"github.com/yhat/scrape"
	"golang.org/x/net/html"
	"strings"
)

// ErrWordNotFound is returned by New or NewFromFileOrURL if the requested word
// isn't found.
var ErrWordNotFound error = laroussefr.ErrWordNotFound

type Tense string

const (
	Present        Tense = "- Présent"
	Imparfait      Tense = "- Imparfait"
	PasseSimple    Tense = "- Passé simple"
	Futur          Tense = "- Futur"
	PasseCompose   Tense = "- Passé composé"
	PlusQueParfait Tense = "- Plus-que-parfait"
	PasseAnterieur Tense = "- Passé antérieur"
	FuturAnterieur Tense = "- Futur antérieur"
	Passe          Tense = "- Passé"

	urlConj = "https://www.larousse.fr/conjugaison/francais/"
)

type Result struct {
	PageID       int
	Indicatif    map[string][]string
	Subjonctif   map[string][]string
	Confitionnel map[string][]string
	Imperatif    map[string][]string
	Infinitif    map[string][]string
	Participe    map[string][]string
	SeeAlso      []string
}

func New(word string) (Result, error) {
	if word == "" {
		return Result{}, laroussefr.NewError("New", word, "Empty string")
	}
	if strings.ContainsRune(word, ' ') {
		word = strings.ReplaceAll(word, " ", "-")
	}
	url := urlConj + word
	return NewFromFileOrURL(url)
}

func NewFromFileOrURL(in string) (Result, error) {
	if !scrapeutil.FileExists(in) {
		ok, message := isURL(in)
		if !ok {
			return Result{}, laroussefr.NewError("NewFromFileOrURL", in, "Bad URL: "+message)
		}
	}

	doc, err := scrapeutil.HTMLRoot(in)
	if err != nil {
		return Result{}, laroussefr.NewError("NewFromFileOrURL", in, "Download step: "+err.Error())
	}

	if laroussefr.IsWordNotFoundPage(doc) {
		ErrWordNotFound = laroussefr.NewError("NewFromFileOrURL", in, "ErrWordNotFound")
		var res Result
		res.SeeAlso = laroussefr.GetSearchSuggestions(doc)
		return res, ErrWordNotFound
	}

	res, err := newResultFromRoot(doc)
	if err != nil {
		return Result{}, laroussefr.NewError("NewFromFileOrURL", in, "Scrape step: "+err.Error())
	}
	return res, err
}

func isURL(str string) (bool, string) {
	ok, message := laroussefr.IsURL(str)
	if !ok {
		return false, message
	}

	substr := "larousse.fr/conjugaison/francais/"
	if !strings.Contains(str, substr) {
		return false, fmt.Sprintf("Must contain \"%s\"", substr)
	}

	if strings.HasSuffix(str, substr) {
		return false, "Missing protocol (http:// or https://)"
	}
	return true, ""
}

// newPageFromRoot returns a new Result from an HTML root.
func newResultFromRoot(doc *html.Node) (Result, error) {
	pageID, err := laroussefr.GetPageID(doc)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}

	ind, err := findInclinations(doc, match.IndicatifNode)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}
	sub, err := findInclinations(doc, match.SubjonctifNode)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}
	con, err := findInclinations(doc, match.ConditionnelNode)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}
	imp, err := findInclinations(doc, match.ImperatifNode)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}
	inf, err := findInclinations(doc, match.InfinitifNode)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}
	part, err := findInclinations(doc, match.ParticipeNode)
	if err != nil {
		return Result{}, laroussefr.NewError("newResultFromRoot", "", err.Error())
	}

	result := Result{
		PageID:       pageID,
		Indicatif:    ind,
		Subjonctif:   sub,
		Confitionnel: con,
		Imperatif:    imp,
		Infinitif:    inf,
		Participe:    part,
	}

	return result, err
}

type Matcher = func(*html.Node) bool

func findInclinations(doc *html.Node, fn Matcher) (map[string][]string, error) {
	defNode, ok := scrape.Find(doc, fn)
	if !ok {
		return nil, laroussefr.NewError("", "", "")
	}

	out, err := parse.ConjNode(defNode)
	if err != nil {
		return nil, laroussefr.NewError("", "", err.Error())
	}

	return out, nil
}
