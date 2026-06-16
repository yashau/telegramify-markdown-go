package tgmd

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

const (
	// RichMessageMaxLen is Telegram Bot API 10.1's text limit for rich
	// messages. Telegram documents this as 32768 UTF-8 characters in the rich
	// message text, including custom emoji alternative text and formula source.
	RichMessageMaxLen = 32768

	// RichMessageMaxBlocks is Telegram Bot API 10.1's rich message block limit,
	// including nested blocks, list items, ordered list items, table rows,
	// quotation blocks, and details blocks.
	RichMessageMaxBlocks = 500

	// RichMessageMaxNestingLevels is Telegram Bot API 10.1's rich message
	// nesting limit for formatting and blocks.
	RichMessageMaxNestingLevels = 16

	// RichMessageMaxMediaAttachments is Telegram Bot API 10.1's rich message
	// total media attachment limit.
	RichMessageMaxMediaAttachments = 50

	// RichMessageMaxTableColumns is Telegram Bot API 10.1's rich table column
	// limit.
	RichMessageMaxTableColumns = 20
)

var (
	richHTMLMarkdown = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
	)
	richHTMLInputTagRE      = regexp.MustCompile(`<input\b[^>]*>`)
	richHTMLDisabledAttrRE  = regexp.MustCompile(`\sdisabled(?:=""|="disabled")?`)
	richHTMLEmptyBoolAttrRE = regexp.MustCompile(`\schecked=""`)
)

// InputRichMessage describes a Telegram Bot API InputRichMessage payload.
// Exactly one of Markdown or HTML must be set when sending it to Telegram.
type InputRichMessage struct {
	HTML                string `json:"html,omitempty"`
	Markdown            string `json:"markdown,omitempty"`
	IsRTL               bool   `json:"is_rtl,omitempty"`
	SkipEntityDetection bool   `json:"skip_entity_detection,omitempty"`
}

// InputRichMessageContent represents Telegram Bot API InputRichMessageContent,
// used when rich content is returned from inline, guest, or Web App queries.
type InputRichMessageContent struct {
	RichMessage InputRichMessage `json:"rich_message"`
}

// RichOption configures InputRichMessage generation.
type RichOption func(*richConfig)

type richConfig struct {
	isRTL               bool
	skipEntityDetection bool
}

func applyRichOptions(opts []RichOption) richConfig {
	var cfg richConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// Richify returns a Bot API 10.1 InputRichMessage payload using Telegram's
// rich Markdown format.
//
// Telegram's rich Markdown is compatible with GitHub Flavored Markdown where
// possible and supports rich-only syntax such as tables, media blocks,
// footnotes, formulas, custom emoji, date-times, details blocks, collages, and
// slideshows. This function intentionally passes the Markdown through unchanged
// so Telegram can apply the documented parser exactly.
func Richify(markdown string, opts ...RichOption) InputRichMessage {
	cfg := applyRichOptions(opts)
	return InputRichMessage{
		Markdown:            markdown,
		IsRTL:               cfg.isRTL,
		SkipEntityDetection: cfg.skipEntityDetection,
	}
}

// RichifyMarkdown is an explicit alias for Richify.
func RichifyMarkdown(markdown string, opts ...RichOption) InputRichMessage {
	return Richify(markdown, opts...)
}

// RichifyHTML returns a Bot API 10.1 InputRichMessage payload using Telegram's
// rich HTML format. The HTML is passed through unchanged and should use tags
// supported by Telegram's rich message HTML parser.
func RichifyHTML(html string, opts ...RichOption) InputRichMessage {
	cfg := applyRichOptions(opts)
	return InputRichMessage{
		HTML:                html,
		IsRTL:               cfg.isRTL,
		SkipEntityDetection: cfg.skipEntityDetection,
	}
}

// ConvertToRichHTML converts GitHub Flavored Markdown to Telegram rich HTML and
// wraps it in an InputRichMessage. Raw HTML is preserved so Telegram-specific
// tags such as <tg-spoiler>, <tg-reference>, <tg-map>, <tg-collage>, and
// <tg-math-block> can be embedded directly. The draft-only <tg-thinking> block
// is preserved for sendRichMessageDraft.
func ConvertToRichHTML(markdown string, opts ...RichOption) (InputRichMessage, error) {
	var buf bytes.Buffer
	if err := richHTMLMarkdown.Convert([]byte(markdown), &buf); err != nil {
		return InputRichMessage{}, err
	}
	return RichifyHTML(normalizeRichHTML(buf.String()), opts...), nil
}

// Validate checks the documented send-side InputRichMessage constraints that can
// be verified before Telegram parses the rich message body.
func (m InputRichMessage) Validate() error {
	hasHTML := m.HTML != ""
	hasMarkdown := m.Markdown != ""
	if hasHTML == hasMarkdown {
		return fmt.Errorf("exactly one of html or markdown must be set")
	}
	text := m.HTML
	if hasMarkdown {
		text = m.Markdown
	}
	if !utf8.ValidString(text) {
		return fmt.Errorf("rich message text must be valid UTF-8")
	}
	textLen := utf8.RuneCountInString(text)
	if textLen > RichMessageMaxLen {
		return fmt.Errorf("rich message text has %d UTF-8 characters, maximum is %d", textLen, RichMessageMaxLen)
	}
	return nil
}

// Format returns "html", "markdown", or an empty string when neither field is
// set. If both fields are set, "html+markdown" is returned to make invalid
// payloads easy to diagnose in tests and logs.
func (m InputRichMessage) Format() string {
	switch {
	case m.HTML != "" && m.Markdown != "":
		return "html+markdown"
	case m.HTML != "":
		return "html"
	case m.Markdown != "":
		return "markdown"
	default:
		return ""
	}
}

func normalizeRichHTML(html string) string {
	html = strings.TrimSpace(html)
	return richHTMLInputTagRE.ReplaceAllStringFunc(html, func(input string) string {
		input = richHTMLDisabledAttrRE.ReplaceAllString(input, "")
		return richHTMLEmptyBoolAttrRE.ReplaceAllString(input, " checked")
	})
}

// WithRichRTL marks generated rich messages as right-to-left.
func WithRichRTL(isRTL bool) RichOption {
	return func(cfg *richConfig) {
		cfg.isRTL = isRTL
	}
}

// WithRichSkipEntityDetection disables Telegram's automatic entity detection
// for generated rich messages.
func WithRichSkipEntityDetection(skip bool) RichOption {
	return func(cfg *richConfig) {
		cfg.skipEntityDetection = skip
	}
}
