package storefront

import "testing"

func TestPartnerEventAnnouncementURL(t *testing.T) {
	const event = "695405438183671204"
	const announcement = "695405438183671205"
	const store = "https://store.steampowered.com/news/app/2217000/view/"
	const community = "https://steamcommunity.com/games/2217000/announcements/detail/"
	e := PartnerEvent{AppID: 2217000, GID: event, ClanSteamID: "103582791473410752",
		AnnouncementBody: PartnerAnnouncementBody{GID: announcement, EventGID: event}}
	for _, tc := range []struct{ upstream, want string }{
		{"", store + event},
		{store + announcement, store + event},
		{community + announcement, community + announcement},
		{community + event, store + event},
		{"https://store.steampowered.com/news/?emclan=103582791473410752&emgid=" + event,
			"https://store.steampowered.com/news/?emclan=103582791473410752&emgid=" + event},
		{"https://store.steampowered.com/news/?emclan=103582791474715178&emgid=716797536413681292", store + event},
	} {
		e.AnnouncementBody.URL = tc.upstream
		if got := e.AnnouncementURL(); got != tc.want || !e.MatchesAnnouncementURL(got) {
			t.Errorf("upstream %q: got %q, want %q", tc.upstream, got, tc.want)
		}
	}
	e.GID = "0"
	if got := e.AnnouncementURL(); got != "" {
		t.Fatalf("inconsistent identity accepted as %q", got)
	}
	e.AnnouncementBody = PartnerAnnouncementBody{GID: "616557663605490241", EventGID: "0"}
	e.AppID = 434000
	if got := e.AnnouncementURL(); got != "https://steamcommunity.com/games/434000/announcements/detail/616557663605490241" {
		t.Fatalf("legacy announcement: %q", got)
	}
}
