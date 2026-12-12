package disgoplus

import (
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

// Tone is a semantic accent colour for a message container.
type Tone int

const (
	ToneNeutral Tone = iota
	ToneInfo
	ToneSuccess
	ToneWarning
	ToneError
)

// Color returns the container accent colour for the tone.
func (t Tone) Color() int {
	switch t {
	case ToneInfo:
		return 0x0000FF
	case ToneSuccess:
		return 0x00FF00
	case ToneWarning:
		return 0xFFA500
	case ToneError:
		return 0xFF0000
	default:
		return 0xFFFFFF
	}
}

// V2Flags returns the message flags for a Components V2 message.
func V2Flags(ephemeral bool) discord.MessageFlags {
	flags := discord.MessageFlagIsComponentsV2
	if ephemeral {
		flags |= discord.MessageFlagEphemeral
	}
	return flags
}

// NoMentions returns allowed mentions that ping nobody. The slices are non-nil
// so the payload carries empty arrays instead of nulls.
func NoMentions() *discord.AllowedMentions {
	return &discord.AllowedMentions{
		Parse: []discord.AllowedMentionType{},
		Roles: []snowflake.ID{},
		Users: []snowflake.ID{},
	}
}

// PingMentions returns allowed mentions that notify users and roles (not @everyone).
func PingMentions() *discord.AllowedMentions {
	return &discord.AllowedMentions{
		Parse: []discord.AllowedMentionType{discord.AllowedMentionTypeUsers, discord.AllowedMentionTypeRoles},
	}
}

func orNoMentions(m *discord.AllowedMentions) *discord.AllowedMentions {
	if m == nil {
		return NoMentions()
	}
	return m
}

// Message builds a Components V2 message. A nil mentions pings nobody.
func Message(ephemeral bool, mentions *discord.AllowedMentions, components ...discord.LayoutComponent) discord.MessageCreate {
	return discord.MessageCreate{
		Components:      components,
		Flags:           V2Flags(ephemeral),
		AllowedMentions: orNoMentions(mentions),
	}
}

// UpdateV2 builds a Components V2 edit that also clears any legacy content and embeds.
func UpdateV2(mentions *discord.AllowedMentions, components ...discord.LayoutComponent) discord.MessageUpdate {
	if components == nil {
		components = []discord.LayoutComponent{}
	}
	return discord.MessageUpdate{
		Content:         new(""),
		Embeds:          &[]discord.Embed{},
		Components:      &components,
		Flags:           new(discord.MessageFlagIsComponentsV2),
		AllowedMentions: orNoMentions(mentions),
	}
}

// Card builds an accent-coloured container; nil children are dropped.
func Card(accent int, children ...discord.ContainerSubComponent) discord.ContainerComponent {
	kept := make([]discord.ContainerSubComponent, 0, len(children))
	for _, child := range children {
		if child != nil {
			kept = append(kept, child)
		}
	}
	return discord.NewContainer(kept...).WithAccentColor(accent)
}

// Header renders a "## title" heading with an optional body and thumbnail.
func Header(title, body, thumbnailURL string) discord.ContainerSubComponent {
	text := "## " + title
	if body != "" {
		text += "\n" + body
	}
	display := discord.NewTextDisplay(text)
	if thumbnailURL == "" {
		return display
	}
	return discord.SectionComponent{
		Components: []discord.SectionSubComponent{display},
		Accessory:  discord.NewThumbnail(thumbnailURL),
	}
}

// Field is a name/value pair rendered as markdown text.
type Field struct {
	Name  string
	Value string
	// Block renders the value on its own line below the name.
	Block bool
}

// Fields renders fields as one text display, skipping empty values. Nil when nothing is left.
func Fields(fields ...Field) discord.ContainerSubComponent {
	lines := make([]string, 0, len(fields))
	for _, f := range fields {
		if f.Value == "" {
			continue
		}
		if f.Block {
			lines = append(lines, "**"+f.Name+"**\n"+f.Value)
			continue
		}
		lines = append(lines, "**"+f.Name+":** "+f.Value)
	}
	if len(lines) == 0 {
		return nil
	}
	return discord.NewTextDisplay(strings.Join(lines, "\n"))
}

const maxGalleryItems = 10

// Gallery renders up to 10 images; nil when there are none.
func Gallery(urls ...string) discord.ContainerSubComponent {
	items := make([]discord.MediaGalleryItem, 0, len(urls))
	for _, url := range urls {
		if url == "" {
			continue
		}
		if len(items) == maxGalleryItems {
			break
		}
		items = append(items, discord.MediaGalleryItem{Media: discord.UnfurledMediaItem{URL: url}})
	}
	if len(items) == 0 {
		return nil
	}
	return discord.NewMediaGallery(items...)
}

// Footer renders small text; nil for empty text.
func Footer(text string) discord.ContainerSubComponent {
	if text == "" {
		return nil
	}
	return discord.NewTextDisplay("-# " + text)
}

// Notice builds a one-card message with a single text display.
func Notice(tone Tone, text string, ephemeral bool) discord.MessageCreate {
	return Message(ephemeral, NoMentions(), Card(tone.Color(), discord.NewTextDisplay(text)))
}

// Truncate cuts s to limit runes, ending with an ellipsis when cut.
func Truncate(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	if limit <= 0 {
		return ""
	}
	return string(runes[:limit-1]) + "…"
}

func walk(components []discord.LayoutComponent, visit func(discord.Component)) {
	for _, c := range components {
		visitTree(c, visit)
	}
}

func visitTree(c discord.Component, visit func(discord.Component)) {
	visit(c)
	switch v := c.(type) {
	case discord.ContainerComponent:
		for _, child := range v.Components {
			visitTree(child, visit)
		}
	case discord.SectionComponent:
		for _, child := range v.Components {
			visitTree(child, visit)
		}
	}
}

// MediaURLs returns every media gallery item URL in order.
func MediaURLs(components []discord.LayoutComponent) []string {
	var urls []string
	walk(components, func(c discord.Component) {
		gallery, ok := c.(discord.MediaGalleryComponent)
		if !ok {
			return
		}
		for _, item := range gallery.Items {
			urls = append(urls, item.Media.URL)
		}
	})
	return urls
}

// TextContent returns every text display content joined by newlines.
func TextContent(components []discord.LayoutComponent) string {
	var parts []string
	walk(components, func(c discord.Component) {
		if text, ok := c.(discord.TextDisplayComponent); ok {
			parts = append(parts, text.Content)
		}
	})
	return strings.Join(parts, "\n")
}
