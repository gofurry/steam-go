package steamnews

import "testing"

func TestAnnouncementAuthor(t *testing.T) {
	const title = "Jump Fortress Jump4Charity"
	const timestamp = 1795295781
	item := NewsItem{AppID: 440, Title: title, Date: timestamp, FeedName: "steam_community_announcements", Author: "erics"}
	news := AppNews{AppID: 440, NewsItems: []NewsItem{item}}
	if got := news.AnnouncementAuthor(title, timestamp); got != item.Author {
		t.Fatalf("author = %q", got)
	}
	if got := news.AnnouncementAuthor(title, timestamp-1); got != "" {
		t.Fatalf("different announcement matched %q", got)
	}
	item.Author = "different"
	news.NewsItems = append(news.NewsItems, item)
	if got := news.AnnouncementAuthor(title, timestamp); got != "" {
		t.Fatalf("ambiguous author = %q", got)
	}
}
