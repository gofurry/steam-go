package storefront

import (
	"net/url"
	"strconv"
)

const steamNews = "https://store.steampowered.com/news/"
const steamCommunity = "https://steamcommunity.com/"

// AnnouncementURL returns the upstream article URL when it identifies this
// event. Otherwise it uses the Store event route, or the Community announcement
// route for legacy entries whose Store event ID is zero.
func (e PartnerEvent) AnnouncementURL() string {
	if !e.hasAnnouncementIdentity() {
		return ""
	}
	if raw := e.AnnouncementBody.URL; e.MatchesAnnouncementURL(raw) {
		return raw
	}
	app := strconv.FormatUint(uint64(e.AppID), 10)
	if e.GID != "0" {
		return steamNews + "app/" + app + "/view/" + e.GID
	}
	return steamCommunity + "games/" + app + "/announcements/detail/" + e.AnnouncementBody.GID
}

// MatchesAnnouncementURL reports whether a Steam URL carries the correct
// identity for its route. Store URLs use event IDs and Community URLs use
// announcement IDs.
func (e PartnerEvent) MatchesAnnouncementURL(raw string) bool {
	if !e.hasAnnouncementIdentity() {
		return false
	}
	app := strconv.FormatUint(uint64(e.AppID), 10)
	detail := "/announcements/detail/" + e.AnnouncementBody.GID
	switch raw {
	case steamCommunity + "games/" + app + detail,
		steamCommunity + "ogg/" + app + detail,
		steamCommunity + "announcements/detail/" + e.AnnouncementBody.GID:
		return true
	}
	if e.GID == "0" {
		return false
	}
	if raw == steamNews+"app/"+app+"/view/"+e.GID {
		return true
	}
	if !decimalEventID(e.ClanSteamID) {
		return false
	}
	query := url.Values{"emclan": {e.ClanSteamID}, "emgid": {e.GID}}.Encode()
	return raw == steamNews+"?"+query || raw == steamNews+"?emgid="+e.GID+"&emclan="+e.ClanSteamID
}

func (e PartnerEvent) hasAnnouncementIdentity() bool {
	return e.AppID != 0 && decimalEventID(e.AnnouncementBody.GID) &&
		e.GID == e.AnnouncementBody.EventGID && (e.GID == "0" || decimalEventID(e.GID))
}

func decimalEventID(raw string) bool {
	n, err := strconv.ParseUint(raw, 10, 64)
	return err == nil && n != 0 && strconv.FormatUint(n, 10) == raw
}
