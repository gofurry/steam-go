package freeclaim

import "golang.org/x/net/html"

func tokenAttr(token html.Token, key string) string {
	for _, attr := range token.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}
