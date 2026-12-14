package storefront

import (
	"github.com/gofurry/steam-go/api/storebrowseservice"
	"testing"
)

func TestStoreBrowseLanguage(t *testing.T) {
	for _, tt := range []struct {
		language, additional int32
		code                 string
		valid                bool
	}{
		{0, -1, "en", true}, {6, -1, "zh-Hans", true}, {7, -1, "zh-Hant", true}, {27, -1, "es-419", true},
		{-1, 0, "af", true}, {-1, 8, "be", true}, {-1, 10, "ca", true}, {-1, 17, "ka", true}, {-1, 28, "kk", true},
		{999, -1, "", true}, {-1, 999, "", true}, {-1, -1, "", false}, {0, 0, "", false}, {-2, 0, "", false},
	} {
		no, yes := false, true
		got, ok := StoreBrowseLanguage(storebrowseservice.SupportedLanguage{ELanguage: &tt.language, EAdditionalLanguage: &tt.additional, Supported: &no, FullAudio: &yes})
		if ok != tt.valid || got.Code != tt.code || got.Known != (tt.code != "") {
			t.Fatalf("%+v: %+v", tt, got)
		}
		if ok && (got.Interface == nil || *got.Interface || got.FullAudio == nil || !*got.FullAudio || got.Subtitles != nil || got.SteamName == "") {
			t.Fatalf("lost evidence: %+v", got)
		}
	}
	if _, ok := StoreBrowseLanguage(storebrowseservice.SupportedLanguage{}); ok {
		t.Fatal("missing language must not become English")
	}
	for _, code := range append(platformCodes[:], additionalCodes[:]...) {
		if d, ok := LookupLanguage(code); !ok || d.Code != code {
			t.Fatalf("unknown registry key: %s", code)
		}
	}
}
