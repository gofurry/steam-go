package storefront

import (
	"strconv"

	"github.com/gofurry/steam-go/api/storebrowseservice"
)

// Numeric indexes from Valve's Store client (main.js DRIuGugL, 2026-12-14).
// Only keys into the existing registry belong here. Steam China (29) uses
// Simplified Chinese. Indonesian and Malay also have older additional IDs.
var platformCodes = [...]string{
	"en", "de", "fr", "it", "ko", "es", "zh-Hans", "zh-Hant",
	"ru", "th", "ja", "pt", "pl", "da", "nl", "fi",
	"no", "sv", "hu", "cs", "ro", "tr", "pt-BR", "bg",
	"el", "ar", "uk", "es-419", "vi", "zh-Hans", "id", "ms",
}

var additionalCodes = [...]string{
	"af", "sq", "am", "hy", "as", "az", "bn", "eu",
	"be", "bs", "ca", "chr", "hr", "prs", "et", "fil",
	"gl", "ka", "gu", "pa-Guru", "ha", "he", "hi", "is",
	"ig", "id", "ga", "kn", "kk", "km", "quc", "rw",
	"kok", "ky", "lv", "lt", "lb", "mk", "ms", "ml",
	"mt", "mi", "mr", "mn", "ne", "or", "fa", "qu",
	"sco", "sr", "pa-Arab", "sd", "si", "sk", "sl", "ckb",
	"st", "sw", "tg", "ta", "tt", "te", "ti", "tn",
	"tk", "ur", "ug", "uz", "ca-valencia", "cy", "wo", "xh",
	"yo", "zu",
}

// StoreBrowseLanguage converts a single GetItems row to the same model as
// ParseSupportedLanguages. The bool reports an unambiguous numeric identity.
// Unrecognized IDs remain identifiable with Known=false and an empty Code.
func StoreBrowseLanguage(row storebrowseservice.SupportedLanguage) (LanguageSupport, bool) {
	id, extra := row.ELanguage, row.EAdditionalLanguage
	if id != nil && *id < -1 || extra != nil && *extra < -1 {
		return LanguageSupport{}, false
	}
	primary := id != nil && *id >= 0
	additional := extra != nil && *extra >= 0
	if primary == additional {
		return LanguageSupport{}, false
	}
	keys, label := platformCodes[:], "elanguage"
	if additional {
		id, keys, label = extra, additionalCodes[:], "eadditionallanguage"
	}
	result := LanguageSupport{Interface: row.Supported, Subtitles: row.Subtitles, FullAudio: row.FullAudio, Tier: LanguageTierUnknown}
	if int(*id) < len(keys) {
		if d, ok := LookupLanguage(keys[*id]); ok {
			result.Code, result.SteamName, result.Tier = d.Code, d.SteamName, d.Tier
			result.SteamAPICode, result.SteamWebCode, result.Known = d.SteamAPICode, d.SteamWebCode, true
			return result, true
		}
	}
	result.SteamName = label + "=" + strconv.FormatInt(int64(*id), 10)
	return result, true
}
