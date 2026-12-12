package tts

import (
	"html"
	"regexp"
	"strings"
)

var (
	ssmlSub      = regexp.MustCompile(`(?s)<sub\b[^>]*\balias\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>.*?</sub>`)
	ssmlBreak    = regexp.MustCompile(`<break\b[^>]*>`)
	ssmlBlockTag = regexp.MustCompile(`</?(?:speak|p|s)\b[^>]*>`)
	ssmlAnyTag   = regexp.MustCompile(`<[^>]*>`)
	spaceBeforeP = regexp.MustCompile(`\s+([,.;:!?])`)
	longEllipsis = regexp.MustCompile(`\.{4,}`)
	runsOfSpaces = regexp.MustCompile(`\s+`)
)

// ssmlToText turns SSML into plain text for providers that read tags aloud. Breaks become an
// ellipsis, which ElevenLabs v3/v4 and the LLM-based voices treat as a pause.
func ssmlToText(ssml string) string {
	s := ssmlSub.ReplaceAllString(ssml, "$1$2")
	s = ssmlBreak.ReplaceAllString(s, " ... ")
	s = ssmlBlockTag.ReplaceAllString(s, " ")
	s = ssmlAnyTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = runsOfSpaces.ReplaceAllString(s, " ")
	s = spaceBeforeP.ReplaceAllString(s, "$1")
	s = longEllipsis.ReplaceAllString(s, "...")
	return strings.TrimSpace(s)
}
