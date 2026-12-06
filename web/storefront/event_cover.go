package storefront

import (
	"encoding/json"
	"regexp"
	"strconv"
)

var partnerImageName = regexp.MustCompile(`(?i)^[0-9a-f]{40}\.(jpg|jpeg|png|gif|webp)$`)

// CoverURL returns the event's localized capsule, falling back to its title
// image and to English (Steam language 0). The clan ID and file name come
// from the Storefront response. Missing or invalid image metadata is ignored.
func (e PartnerEvent) CoverURL(language int) string {
	return PartnerEventCoverURL(e.AnnouncementBody.ClanID, e.JSONData, language)
}

// PartnerEventCoverURL resolves raw Steam partner event image metadata.
func PartnerEventCoverURL(clan string, data json.RawMessage, language int) string {
	clanID, err := strconv.ParseUint(clan, 10, 32)
	if err != nil || clanID == 0 || strconv.FormatUint(clanID, 10) != clan {
		return ""
	}

	if len(data) == 0 {
		return ""
	}
	if data[0] == '"' {
		var encoded string
		if json.Unmarshal(data, &encoded) != nil {
			return ""
		}
		data = []byte(encoded)
	}
	var images struct {
		Capsules []string `json:"localized_capsule_image"`
		Titles   []string `json:"localized_title_image"`
	}
	if json.Unmarshal(data, &images) != nil {
		return ""
	}
	for _, index := range []int{language, 0} {
		for _, localized := range [][]string{images.Capsules, images.Titles} {
			if index >= 0 && index < len(localized) && partnerImageName.MatchString(localized[index]) {
				return "https://clan.fastly.steamstatic.com/images/" + clan + "/" + localized[index]
			}
		}
	}
	return ""
}
