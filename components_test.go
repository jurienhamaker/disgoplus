package disgoplus

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func TestCardDropsNilChildren(t *testing.T) {
	card := Card(0xFF0000, Header("t", "", ""), Gallery(), Footer(""), Fields(), Footer("f"))
	if len(card.Components) != 2 {
		t.Fatalf("got %d children, want 2", len(card.Components))
	}
	if card.AccentColor != 0xFF0000 {
		t.Fatalf("accent = %x", card.AccentColor)
	}
}

func TestFields(t *testing.T) {
	got := Fields(Field{"A", "1", false}, Field{"B", "", false}, Field{"C", "3", true})
	text := got.(discord.TextDisplayComponent).Content
	if want := "**A:** 1\n**C**\n3"; text != want {
		t.Fatalf("got %q, want %q", text, want)
	}
	if Fields(Field{"A", "", false}) != nil {
		t.Fatal("all-empty fields must return nil")
	}
}

func TestGallery(t *testing.T) {
	if Gallery("", "") != nil {
		t.Fatal("empty gallery must be nil")
	}
	urls := make([]string, 12)
	for i := range urls {
		urls[i] = "https://x/" + string(rune('a'+i))
	}
	if n := len(Gallery(urls...).(discord.MediaGalleryComponent).Items); n != 10 {
		t.Fatalf("got %d items, want 10", n)
	}
}

func TestUpdateV2(t *testing.T) {
	u := UpdateV2(nil)
	if u.Content == nil || *u.Content != "" {
		t.Fatal("content must be cleared")
	}
	if u.Embeds == nil || len(*u.Embeds) != 0 {
		t.Fatal("embeds must be cleared")
	}
	if u.Components == nil {
		t.Fatal("components must be non-nil")
	}
	if u.Flags == nil || *u.Flags&discord.MessageFlagIsComponentsV2 == 0 {
		t.Fatal("v2 flag missing")
	}
	if u.AllowedMentions == nil || len(u.AllowedMentions.Parse) != 0 {
		t.Fatal("nil mentions must ping nobody")
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("héllo wörld", 5); got != "héll…" {
		t.Fatalf("got %q", got)
	}
	if got := Truncate("abc", 3); got != "abc" {
		t.Fatalf("got %q", got)
	}
}

func TestWalkers(t *testing.T) {
	card := Card(0, Header("Title", "body", "https://x/thumb"), Fields(Field{"A", "1", false}), Gallery("https://x/1", "https://x/2"), Footer("foot"))
	comps := []discord.LayoutComponent{card}
	if got := MediaURLs(comps); !reflect.DeepEqual(got, []string{"https://x/1", "https://x/2"}) {
		t.Fatalf("urls = %v", got)
	}
	text := TextContent(comps)
	for _, want := range []string{"## Title\nbody", "**A:** 1", "-# foot"} {
		if !strings.Contains(text, want) {
			t.Fatalf("text %q missing %q", text, want)
		}
	}
}

func TestNoMentionsJSON(t *testing.T) {
	raw, err := json.Marshal(NoMentions())
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"parse":[],"roles":[],"users":[],"replied_user":false}`; string(raw) != want {
		t.Fatalf("got %s, want %s", raw, want)
	}
}
