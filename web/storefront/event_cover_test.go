package storefront

import (
	"encoding/json"
	"testing"
)

func TestPartnerEventCoverURL(t *testing.T) {
	const file = "818ccba597a4ec4630b160a280b4ea5137172268.jpg"
	const want = "https://clan.fastly.steamstatic.com/images/554111/" + file
	const images = `{"localized_capsule_image":["` + file + `",null,null,null,null,null,"../unsafe.jpg"]}`
	encoded, err := json.Marshal(images)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []json.RawMessage{json.RawMessage(images), encoded} {
		if got := PartnerEventCoverURL("554111", input, 6); got != want {
			t.Fatalf("cover = %q", got)
		}
		if got := PartnerEventCoverURL("../554111", input, 6); got != "" {
			t.Fatalf("invalid clan produced %q", got)
		}
	}
	if got := PartnerEventCoverURL("554111", json.RawMessage(`"[]"`), 0); got != "" {
		t.Fatalf("unknown cover = %q", got)
	}
}
