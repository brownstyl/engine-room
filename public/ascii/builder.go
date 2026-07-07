package ascii

import "strings"

type ArtBuilder struct {
	text  string
	style string
}

func NewArtBuilder() *ArtBuilder {
	return &ArtBuilder{
		style: "normal",
	}
}

func (ab *ArtBuilder) AddText(text string) *ArtBuilder {
	ab.text += text
	return ab
}

func (ab *ArtBuilder) SetStyle(style string) *ArtBuilder {
	switch style {
	case "normal", "bold", "italic", "outline":
		ab.style = style
	default:
		panic("invalid style")
	}

	return ab
}

func buildNormal(text string) string {
	lines := make([]string, 8)

	for i := range lines {
		lines[i] = text
	}

	return strings.Join(lines, "\n")

}
func buildBold(text string) string {
	doubled := ""

	for _, ch := range text {
		doubled += string(ch)
		doubled += string(ch)
	}

	lines := make([]string, 8)

	for i := range lines {
		lines[i] = doubled
	}

	return strings.Join(lines, "\n")
}
func buildItalic(text string) string {
	lines := make([]string, 8)

	for i := range lines {
		lines[i] = strings.Repeat(" ", i) + text + text
	}

	return strings.Join(lines, "\n")
}

func buildOutline(text string) string {
	lines := make([]string, 8)

	for i := range lines {
		if i%2 == 0 {
			lines[i] = "+" + text + "+"
		} else {
			lines[i] = "|" + text + "|"
		}
	}

	return strings.Join(lines, "\n")
}

func (ab *ArtBuilder) Build() string {
	switch ab.style {
	case "normal":
		return buildNormal(ab.text)

	case "bold":
		return buildBold(ab.text)

	case "italic":
		return buildItalic(ab.text)

	case "outline":
		return buildOutline(ab.text)
	}

	return ""
}
