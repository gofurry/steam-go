package steamnews

// GetNewsForAppResponse matches ISteamNews/GetNewsForApp/v2.
type GetNewsForAppResponse struct {
	AppNews AppNews `json:"appnews"`
}

// AppNews is the app news payload.
type AppNews struct {
	AppID     uint32     `json:"appid"`
	NewsItems []NewsItem `json:"newsitems"`
	Count     int        `json:"count"`
}

// NewsItem matches Valve's news item structure.
type NewsItem struct {
	GID           string   `json:"gid"`
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	IsExternalURL bool     `json:"is_external_url"`
	Author        string   `json:"author"`
	Contents      string   `json:"contents"`
	FeedLabel     string   `json:"feedlabel"`
	Date          int64    `json:"date"`
	FeedName      string   `json:"feedname"`
	FeedType      int      `json:"feed_type"`
	AppID         uint32   `json:"appid"`
	Tags          []string `json:"tags"`
}

// AnnouncementAuthor returns the reported author of an exact Community
// Announcements match by title and timestamp. An ambiguous match provides
// no attribution.
func (n AppNews) AnnouncementAuthor(title string, timestamp int64) string {
	if n.AppID == 0 || title == "" || timestamp <= 0 {
		return ""
	}
	var author string
	for _, item := range n.NewsItems {
		if item.AppID != n.AppID || item.FeedName != "steam_community_announcements" || item.Title != title || item.Date != timestamp || item.Author == "" {
			continue
		}
		if author != "" && author != item.Author {
			return ""
		}
		author = item.Author
	}
	return author
}
