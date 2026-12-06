package freeclaim

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	defaultSearchCount = 50
	defaultSearchOS    = "win"
	defaultSearchSNR   = "1_7_7_7000_7"
)

type SearchPromotionsOptions struct {
	Query string
	Start int
	Count int
	OS    string
	SNR   string
}

type FreePromotion struct {
	AppID         uint32
	Title         string
	StoreURL      string
	CapsuleURL    string
	OriginalPrice string
	FinalPrice    string
	Discount      string
}

type searchResultsEnvelope struct {
	Success     int    `json:"success"`
	ResultsHTML string `json:"results_html"`
	TotalCount  int    `json:"total_count"`
}

func (c *Client) SearchPromotions(ctx context.Context, opts *SearchPromotionsOptions) ([]FreePromotion, error) {
	query := url.Values{}
	query.Set("query", "")
	query.Set("start", "0")
	query.Set("count", strconv.Itoa(defaultSearchCount))
	query.Set("dynamic_data", "")
	query.Set("force_infinite", "1")
	query.Set("specials", "1")
	query.Set("maxprice", "free")
	query.Set("os", defaultSearchOS)
	query.Set("snr", defaultSearchSNR)
	query.Set("infinite", "1")

	if opts != nil {
		query.Set("query", strings.TrimSpace(opts.Query))
		if opts.Start < 0 {
			return nil, &Error{Code: ErrorCodeRequestBuild, Op: "search_promotions", Message: "start must not be negative"}
		}
		if opts.Start > 0 {
			query.Set("start", strconv.Itoa(opts.Start))
		}
		if opts.Count != 0 {
			if opts.Count < 1 {
				return nil, &Error{Code: ErrorCodeRequestBuild, Op: "search_promotions", Message: "count must be greater than zero"}
			}
			query.Set("count", strconv.Itoa(opts.Count))
		}
		if osName := strings.TrimSpace(opts.OS); osName != "" {
			query.Set("os", osName)
		}
		if snr := strings.TrimSpace(opts.SNR); snr != "" {
			query.Set("snr", snr)
		}
	}

	rawURL := resolveURL(c.storeBaseURL, "/search/results/")
	rawURL.RawQuery = query.Encode()
	result, err := c.doRequestWithJar(ctx, nil, http.MethodGet, rawURL.String(), nil, "", nil, "search_promotions")
	if err != nil {
		return nil, err
	}
	if result.Block != nil {
		return nil, &Error{Code: ErrorCodeVerify, Op: "search_promotions", Message: result.Block.Message}
	}
	if result.StatusCode < http.StatusOK || result.StatusCode >= http.StatusMultipleChoices {
		return nil, &Error{Code: ErrorCodeHTTPStatus, Op: "search_promotions", Message: fmt.Sprintf("unexpected status %d: %s", result.StatusCode, strings.TrimSpace(string(result.Body)))}
	}

	var envelope searchResultsEnvelope
	if err := json.Unmarshal(result.Body, &envelope); err != nil {
		return nil, &Error{Code: ErrorCodeDecode, Op: "search_promotions", Message: "decode search response failed", Err: err}
	}
	if envelope.Success != 1 {
		return nil, &Error{Code: ErrorCodeVerify, Op: "search_promotions", Message: fmt.Sprintf("store search returned success=%d", envelope.Success)}
	}
	return parseSearchResultsHTML(envelope.ResultsHTML, c.storeBaseURL)
}

func parseSearchResultsHTML(markup string, base *url.URL) ([]FreePromotion, error) {
	tokens := html.NewTokenizer(strings.NewReader(markup))
	promotions := []FreePromotion{}
	var row *promotionRow
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken && tokens.Err() != io.EOF {
			return nil, tokens.Err()
		}
		token := tokens.Token()
		// An anchor starts or ends a result. EOF also closes a final partial row.
		if kind == html.ErrorToken || token.DataAtom == atom.A {
			if row != nil {
				if promotion, ok := row.promotion(); ok {
					promotions = append(promotions, promotion)
				}
				row = nil
			}
			if kind == html.ErrorToken {
				return promotions, nil
			}
			if kind != html.EndTagToken && slices.Contains(strings.Fields(tokenAttr(token, "class")), "search_result_row") {
				row = readPromotionRow(token, base)
			}
			continue
		}
		if row != nil {
			row.read(token)
		}
	}
}

type promotionRow struct {
	appID         uint32
	storeURL      string
	capsuleURL    string
	hasImage      bool
	hasPriceBlock bool
	freeDiscount  bool
	text          [4]promotionText
}

type promotionText struct {
	class string
	tag   string
	depth int
	value strings.Builder
}

func readPromotionRow(anchor html.Token, base *url.URL) *promotionRow {
	appIDText, _, _ := strings.Cut(tokenAttr(anchor, "data-ds-appid"), ",")
	appID, err := strconv.ParseUint(strings.TrimSpace(appIDText), 10, 32)
	if err != nil || appID == 0 {
		return nil
	}
	storeURL := tokenAttr(anchor, "href")
	if base != nil && storeURL != "" {
		if parsed, err := url.Parse(storeURL); err == nil {
			storeURL = base.ResolveReference(parsed).String()
		}
	}
	return &promotionRow{appID: uint32(appID), storeURL: storeURL, text: [4]promotionText{
		{class: "title"}, {class: "discount_original_price"}, {class: "discount_final_price"}, {class: "discount_pct"},
	}}
}

func (r *promotionRow) read(token html.Token) {
	switch token.Type {
	case html.StartTagToken, html.SelfClosingTagToken:
		classes := strings.Fields(tokenAttr(token, "class"))
		if token.Data == "img" && !r.hasImage {
			r.hasImage = true
			r.capsuleURL = tokenAttr(token, "src")
		}
		if !r.hasPriceBlock && slices.Contains(classes, "discount_block") {
			r.hasPriceBlock = true
			r.freeDiscount = tokenAttr(token, "data-discount") == "100" && tokenAttr(token, "data-price-final") == "0"
		}
		for i := range r.text {
			field := &r.text[i]
			if field.tag == "" && slices.Contains(classes, field.class) {
				field.tag = token.Data
				if token.Type == html.StartTagToken {
					field.depth = 1
				}
			} else if token.Type == html.StartTagToken && field.depth > 0 && field.tag == token.Data {
				field.depth++
			}
		}
	case html.EndTagToken, html.TextToken:
		for i := range r.text {
			field := &r.text[i]
			if field.depth <= 0 {
				continue
			}
			if token.Type == html.EndTagToken && token.Data == field.tag {
				field.depth--
			}
			if token.Type == html.TextToken {
				field.value.WriteString(token.Data)
			}
		}
	}
}

func (r *promotionRow) promotion() (FreePromotion, bool) {
	original := strings.TrimSpace(r.text[1].value.String())
	if !r.freeDiscount || original == "" {
		return FreePromotion{}, false
	}
	discount := strings.TrimSpace(r.text[3].value.String())
	if discount == "" {
		discount = "-100%"
	}
	return FreePromotion{
		AppID: r.appID, StoreURL: r.storeURL, CapsuleURL: r.capsuleURL,
		Title: strings.TrimSpace(r.text[0].value.String()), OriginalPrice: original,
		FinalPrice: strings.TrimSpace(r.text[2].value.String()), Discount: discount,
	}, true
}
