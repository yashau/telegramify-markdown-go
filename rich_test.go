package tgmd

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRichifyMarkdownPayload(t *testing.T) {
	input := documentedRichMarkdown()

	got := Richify(input, WithRichRTL(true), WithRichSkipEntityDetection(true))

	if got.Format() != "markdown" {
		t.Fatalf("format = %q, want markdown", got.Format())
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("validate rich markdown: %v", err)
	}
	if got.Markdown != input {
		t.Fatalf("markdown = %q, want %q", got.Markdown, input)
	}
	if got.HTML != "" {
		t.Fatalf("html = %q, want empty", got.HTML)
	}
	if !got.IsRTL {
		t.Fatal("is_rtl = false, want true")
	}
	if !got.SkipEntityDetection {
		t.Fatal("skip_entity_detection = false, want true")
	}

	body := mustMarshalJSON(t, got)
	assertJSONField(t, body, "markdown", input)
	assertJSONField(t, body, "is_rtl", true)
	assertJSONField(t, body, "skip_entity_detection", true)
	assertNoJSONField(t, body, "html")
}

func TestRichifyMarkdownPreservesDocumentedSyntax(t *testing.T) {
	got := Richify(documentedRichMarkdown()).Markdown

	for _, want := range []string{
		"__bold text__",
		"_italic text_",
		"~~strikethrough text~~",
		"`inline fixed-width code`",
		"==marked text==",
		"||spoiler||",
		"[inline URL](https://t.me/)",
		"[inline e-mail](mailto:user@example.com)",
		"[inline phone number](tel:+123456789)",
		"[inline mention of a user](tg://user?id=123456789)",
		"![👍](tg://emoji?id=5368324170671202286)",
		"![22:45 tomorrow](tg://time?unix=1647531900&format=wDT)",
		"$x^2 + y^2$",
		"\\#hashtag $USD +12345678901",
		"all the text above was on the same line",
		"# Heading 1",
		"## Heading 2",
		"##### Heading 5",
		"###### Heading 6",
		"```python",
		"```math",
		"---",
		"- unordered list item",
		"* unordered list item",
		"+ unordered list item",
		"1. ordered list item",
		"2. ordered list item",
		"- [ ] task list item",
		"- [x] completed task list item",
		">Block quotation started",
		">The last line of the block quotation",
		"![](https://telegram.org/example/photo.jpg)",
		"![](https://telegram.org/example/video.mp4)",
		"![](https://telegram.org/example/audio.mp3)",
		"![](https://telegram.org/example/audio.ogg)",
		"![](https://telegram.org/example/animation.gif)",
		"![](https://telegram.org/example/photo.jpg \"Photo caption\")",
		"![](https://telegram.org/example/video.mp4 \"Video caption\")",
		"![](https://telegram.org/example/audio.mp3 \"Audio caption\")",
		"![](https://telegram.org/example/audio.ogg \"Voice note caption\")",
		"![](https://telegram.org/example/animation.gif \"Animation caption\")",
		"| Header 1 | Header 2 |",
		"Text with a reference[^id1]",
		"[^id1]: Definition of the first footnote.",
		"$$E = mc^2$$",
		"## Example Nested Syntax Report for _Q1_",
		"<u>In inline tags, nested **markdown** is parsed</u>",
		"<sup>superscript</sup>",
		"<sub>subscript</sub>",
		"<ins>inserted text</ins>",
		"<details open><summary>Summary with **bold text**</summary>",
		"<tg-collage>",
		"<figcaption>Caption<cite>The Author</cite></figcaption>",
		"<tg-slideshow>",
		"<tg-map lat=\"41.9\" long=\"12.5\" zoom=\"14\"/>",
		"<tg-thinking>Thinking...</tg-thinking>",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("rich markdown missing documented syntax %q in:\n%s", want, got)
		}
	}
}

func TestRichifyHTMLPayload(t *testing.T) {
	input := documentedRichHTML()

	got := RichifyHTML(input)

	if got.Format() != "html" {
		t.Fatalf("format = %q, want html", got.Format())
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("validate rich html: %v", err)
	}
	if got.HTML != input {
		t.Fatalf("html = %q, want %q", got.HTML, input)
	}
	if got.Markdown != "" {
		t.Fatalf("markdown = %q, want empty", got.Markdown)
	}

	body := mustMarshalJSON(t, got)
	assertJSONField(t, body, "html", input)
	assertNoJSONField(t, body, "markdown")
	assertNoJSONField(t, body, "is_rtl")
	assertNoJSONField(t, body, "skip_entity_detection")
}

func TestConvertToRichHTMLRendersGFMAndPreservesTelegramTags(t *testing.T) {
	input := strings.Join([]string{
		"# Heading",
		"",
		"- [x] done",
		"- [ ] todo",
		"",
		"| Left | Right |",
		"|:-----|------:|",
		"| **x** | <tg-spoiler>y</tg-spoiler> |",
		"",
		"<details open><summary>Summary</summary>",
		"",
		"Body with <tg-math>x^2</tg-math>.",
		"",
		"</details>",
		"",
		"```text",
		"disabled text remains in code blocks",
		"```",
		"",
		"<tg-thinking>Thinking...</tg-thinking>",
	}, "\n")

	got, err := ConvertToRichHTML(input, WithRichSkipEntityDetection(true))
	if err != nil {
		t.Fatalf("ConvertToRichHTML: %v", err)
	}

	if got.Format() != "html" {
		t.Fatalf("format = %q, want html", got.Format())
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("validate converted rich html: %v", err)
	}
	for _, want := range []string{
		"<h1>Heading</h1>",
		"<ul>",
		"<input checked type=\"checkbox\"",
		"<input type=\"checkbox\"",
		"<table>",
		"<strong>x</strong>",
		"<tg-spoiler>y</tg-spoiler>",
		"<details open><summary>Summary</summary>",
		"<tg-math>x^2</tg-math>",
		"disabled text remains in code blocks",
		"<tg-thinking>Thinking...</tg-thinking>",
	} {
		if !strings.Contains(got.HTML, want) {
			t.Fatalf("converted rich HTML missing %q in:\n%s", want, got.HTML)
		}
	}
	for _, input := range richHTMLInputTagRE.FindAllString(got.HTML, -1) {
		if strings.Contains(input, "disabled") {
			t.Fatalf("converted rich HTML contains unsupported disabled checkbox attribute in %q:\n%s", input, got.HTML)
		}
	}
	if !got.SkipEntityDetection {
		t.Fatal("skip_entity_detection = false, want true")
	}
}

func TestInputRichMessageContentPayload(t *testing.T) {
	content := InputRichMessageContent{
		RichMessage: Richify("**bold**"),
	}

	body := mustMarshalJSON(t, content)
	rich, ok := body["rich_message"].(map[string]any)
	if !ok {
		t.Fatalf("rich_message field = %#v, want object", body["rich_message"])
	}
	assertJSONField(t, rich, "markdown", "**bold**")
}

func TestInputRichMessageValidate(t *testing.T) {
	tests := []struct {
		name string
		msg  InputRichMessage
		err  string
	}{
		{
			name: "markdown",
			msg:  Richify("hello"),
		},
		{
			name: "html",
			msg:  RichifyHTML("<p>hello</p>"),
		},
		{
			name: "missing content",
			msg:  InputRichMessage{},
			err:  "exactly one",
		},
		{
			name: "both content fields",
			msg:  InputRichMessage{HTML: "<p>hello</p>", Markdown: "hello"},
			err:  "exactly one",
		},
		{
			name: "too long",
			msg:  Richify(strings.Repeat("a", RichMessageMaxLen+1)),
			err:  "maximum",
		},
		{
			name: "invalid utf8",
			msg:  Richify(string([]byte{0xff})),
			err:  "valid UTF-8",
		},
	}

	for _, test := range tests {
		err := test.msg.Validate()
		if test.err == "" {
			if err != nil {
				t.Fatalf("%s: Validate returned %v", test.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), test.err) {
			t.Fatalf("%s: Validate error = %v, want containing %q", test.name, err, test.err)
		}
	}
}

func TestRichMessageLimitsMatchBotAPI10Point1(t *testing.T) {
	if RichMessageMaxLen != 32768 {
		t.Fatalf("RichMessageMaxLen = %d, want 32768", RichMessageMaxLen)
	}
	if RichMessageMaxBlocks != 500 {
		t.Fatalf("RichMessageMaxBlocks = %d, want 500", RichMessageMaxBlocks)
	}
	if RichMessageMaxNestingLevels != 16 {
		t.Fatalf("RichMessageMaxNestingLevels = %d, want 16", RichMessageMaxNestingLevels)
	}
	if RichMessageMaxMediaAttachments != 50 {
		t.Fatalf("RichMessageMaxMediaAttachments = %d, want 50", RichMessageMaxMediaAttachments)
	}
	if RichMessageMaxTableColumns != 20 {
		t.Fatalf("RichMessageMaxTableColumns = %d, want 20", RichMessageMaxTableColumns)
	}
}

func documentedRichMarkdown() string {
	return strings.Join([]string{
		"**bold text**",
		"__bold text__",
		"*italic text*",
		"_italic text_",
		"~~strikethrough text~~",
		"`inline fixed-width code`",
		"==marked text==",
		"||spoiler||",
		"",
		"[inline URL](https://t.me/)",
		"[inline e-mail](mailto:user@example.com)",
		"[inline phone number](tel:+123456789)",
		"[inline mention of a user](tg://user?id=123456789)",
		"![👍](tg://emoji?id=5368324170671202286)",
		"![22:45 tomorrow](tg://time?unix=1647531900&format=wDT)",
		"$x^2 + y^2$",
		"\\#hashtag $USD +12345678901, card: 4242 4242 4242 4242, https://t.me t.me a@t.me /command @username",
		"all the text above was on the same line",
		"",
		"# Heading 1",
		"## Heading 2",
		"### Heading 3",
		"#### Heading 4",
		"##### Heading 5",
		"###### Heading 6",
		"",
		"Paragraph text",
		"",
		"```python",
		"  print('pre-formatted fixed-width code block written in the Python programming language')",
		"```",
		"",
		"---",
		"",
		"- unordered list item",
		"* unordered list item",
		"+ unordered list item",
		"",
		"1. ordered list item",
		"2. ordered list item",
		"",
		"- [ ] task list item",
		"- [x] completed task list item",
		"",
		">Block quotation started",
		">",
		">Block quotation continued on the next line",
		">Block quotation continued on the same line",
		">",
		">The last line of the block quotation",
		"",
		"![](https://telegram.org/example/photo.jpg)",
		"![](https://telegram.org/example/video.mp4)",
		"![](https://telegram.org/example/audio.mp3)",
		"![](https://telegram.org/example/audio.ogg)",
		"![](https://telegram.org/example/animation.gif)",
		"![](https://telegram.org/example/photo.jpg \"Photo caption\")",
		"![](https://telegram.org/example/video.mp4 \"Video caption\")",
		"![](https://telegram.org/example/audio.mp3 \"Audio caption\")",
		"![](https://telegram.org/example/audio.ogg \"Voice note caption\")",
		"![](https://telegram.org/example/animation.gif \"Animation caption\")",
		"",
		"| Header 1 | Header 2 |",
		"|:---------|:--------:|",
		"| left     | center   |",
		"",
		"Text with a reference[^id1] and another one[^id2].",
		"",
		"[^id1]: Definition of the first footnote.",
		"[^id2]: Definition of the second footnote.",
		"",
		"$$E = mc^2$$",
		"",
		"```math",
		"E = mc^2",
		"```",
		"",
		"## Example Nested Syntax Report for _Q1_",
		"Intro with <u>underlined text</u>, ==marked text==, and $x^2 + y^2$.",
		"**Bold _italic <u>underlined italic bold</u> italic_ bold**",
		"<u>In inline tags, nested **markdown** is parsed</u>",
		">Quote with **bold text, ~~strikethrough, and <tg-spoiler>spoiler</tg-spoiler>~~**, plus [a link](https://t.me/).",
		"- List item with `code`, <sup>superscript</sup>, <sub>subscript</sub>, and a footnote[^note]",
		"- Another item with **bold <tg-spoiler><code>spoiler code</code></tg-spoiler>**",
		"- Another item with ~~strikethrough and <ins>inserted text</ins>~~",
		"",
		"| Metric | Value |",
		"|:-------|------:|",
		"| Speed  | **42** <sup>ms</sup> |",
		"| Status | <tg-spoiler>ready</tg-spoiler> |",
		"",
		"[^note]: Footnote with _italic text_ and <u>HTML underline</u>.",
		"",
		"---",
		"# Details blocks can contain Markdown content:",
		"",
		"<details open><summary>Summary with **bold text**</summary>",
		"",
		"### Details heading",
		"- List item with _italic text_",
		"- List item with <tg-spoiler>spoiler</tg-spoiler>",
		"",
		"</details>",
		"",
		"# Collages and slideshows can contain Markdown media blocks:",
		"",
		"<tg-collage>",
		"",
		"![](https://telegram.org/example/photo.jpg)",
		"![](https://telegram.org/example/video.mp4)",
		"",
		"</tg-collage>",
		"",
		"<tg-slideshow>",
		"![](https://telegram.org/example/photo.jpg)",
		"![](https://telegram.org/example/video.mp4)",
		"",
		"</tg-slideshow>",
		"",
		"For formatting features that don't have Markdown syntax, use HTML tags:",
		"<u>underlined text</u>, <ins>underlined text</ins>",
		"<sub>subscript text</sub>",
		"<sup>superscript text</sup>",
		"<a name=\"chapter-1\"></a>",
		"<aside>Pull quote<cite>The Author</cite></aside>",
		"<details open><summary>Title</summary>Content</details>",
		"<tg-map lat=\"41.9\" long=\"12.5\" zoom=\"14\"/>",
		"<tg-collage><img src=\"https://telegram.org/example/photo.jpg\"/><figcaption>Caption<cite>The Author</cite></figcaption></tg-collage>",
		"<tg-slideshow><img src=\"https://telegram.org/example/photo.jpg\"/><video src=\"https://telegram.org/example/video.mp4\"/><figcaption>Slideshow caption<cite>The Author</cite></figcaption></tg-slideshow>",
		"",
		"<tg-thinking>Thinking...</tg-thinking>",
	}, "\n")
}

func documentedRichHTML() string {
	return strings.Join([]string{
		`<a name="chapter-0"></a>`,
		`<b>bold text</b>, <strong>bold text</strong>`,
		`<i>italic text</i>, <em>italic text</em>`,
		`<u>underlined text</u>, <ins>underlined text</ins>`,
		`<s>strikethrough text</s>, <strike>strikethrough text</strike>, <del>strikethrough text</del>`,
		`<code>inline fixed-width code</code>`,
		`<mark>marked text</mark>`,
		`<sub>subscript text</sub>`,
		`<sup>superscript text</sup>`,
		`<tg-spoiler>spoiler</tg-spoiler>`,
		`<a href="#note-1">Reference</a>`,
		`<a href="https://t.me/">inline URL</a>`,
		`<a href="mailto:user@example.com">inline e-mail</a>`,
		`<a href="tel:+123456789">inline phone number</a>`,
		`<a href="tg://user?id=123456789">inline mention of a user</a>`,
		`<a href="#chapter-1">in-document link</a>`,
		`<a name="chapter-1"></a>`,
		`<tg-reference name="note-1">Referenced text</tg-reference>`,
		`<tg-emoji emoji-id="5368324170671202286">👍</tg-emoji>`,
		`<img src="tg://emoji?id=5368324170671202286" alt="👍"/>`,
		`<tg-time unix="1647531900" format="wDT">22:45 tomorrow</tg-time>`,
		`<tg-math>x^2 + y^2</tg-math>`,
		`#hashtag $USD +12345678901, card: 4242 4242 4242 4242, https://t.me t.me a@t.me /command @username`,
		`all the text above was on the same line`,
		`<h1>Heading 1</h1>`,
		`<h2>Heading 2</h2>`,
		`<h3>Heading 3</h3>`,
		`<h4>Heading 4</h4>`,
		`<h5>Heading 5</h5>`,
		`<h6>Heading 6</h6>`,
		`<a name="chapter-2"></a>`,
		`<p>Paragraph text</p>`,
		`<pre>pre-formatted fixed-width code block</pre>`,
		`<pre><code class="language-python">print('hello')</code></pre>`,
		`<footer>Footer text</footer>`,
		`<hr/>`,
		`<ul><li>unordered list item</li></ul>`,
		`<ol><li>ordered list item</li></ol>`,
		`<ol start="3" type="a" reversed><li>ordered list item</li></ol>`,
		`<ol><li value="7" type="i">ordered list item with explicit number</li></ol>`,
		`<ul><li><input type="checkbox" checked>Checked checkbox</li><li><input type="checkbox">Unchecked checkbox</li></ul>`,
		`<blockquote>Block quotation<cite>The Author</cite></blockquote>`,
		`<aside>Pull quote<cite>The Author</cite></aside>`,
		`<img src="https://telegram.org/example/photo.jpg"/>`,
		`<video src="https://telegram.org/example/video.mp4"></video>`,
		`<audio src="https://telegram.org/example/audio.mp3"></audio>`,
		`<audio src="https://telegram.org/example/audio.ogg"></audio>`,
		`<video src="https://telegram.org/example/animation.gif"></video>`,
		`<figure><img src="https://telegram.org/example/photo.jpg" tg-spoiler/><figcaption>Photo caption<cite>Photo credit</cite></figcaption></figure>`,
		`<figure><video src="https://telegram.org/example/video.mp4" tg-spoiler></video><figcaption>Video caption</figcaption></figure>`,
		`<figure><audio src="https://telegram.org/example/audio.mp3"></audio><figcaption>Audio caption</figcaption></figure>`,
		`<figure><audio src="https://telegram.org/example/audio.ogg"></audio><figcaption>Voice note caption</figcaption></figure>`,
		`<figure><video src="https://telegram.org/example/animation.gif" tg-spoiler></video><figcaption>Animation caption</figcaption></figure>`,
		`<tg-map lat="41.9" long="12.5" zoom="14"/>`,
		`<figure><tg-map lat="41.9" long="12.5" zoom="14"/><figcaption>Map caption</figcaption></figure>`,
		`<tg-collage><img src="https://telegram.org/example/photo.jpg"/><video src="https://telegram.org/example/video.mp4"/></tg-collage>`,
		`<tg-collage><video src="https://telegram.org/example/video.mp4"/><img src="https://telegram.org/example/photo.jpg"/><figcaption>Collage caption</figcaption></tg-collage>`,
		`<tg-slideshow><img src="https://telegram.org/example/photo.jpg"/><video src="https://telegram.org/example/video.mp4"/></tg-slideshow>`,
		`<tg-slideshow><video src="https://telegram.org/example/video.mp4"/><img src="https://telegram.org/example/photo.jpg"/><figcaption>Slideshow caption</figcaption></tg-slideshow>`,
		`<table><tr><th>Header 1</th><th>Header 2</th></tr><tr><td>Value 1</td><td>Value 2</td></tr></table>`,
		`<table bordered striped><caption>Table caption</caption><tr><td colspan="2" rowspan="2" align="left">Value</td><td align="center">Value2</td><td align="right">Value3</td></tr><tr><td valign="top">Value4</td><td valign="middle">Value5</td><td valign="bottom">Value6</td></tr><tr><td>Value7</td></tr></table>`,
		`<details><summary>Title</summary>Content</details>`,
		`<details open><summary>Title</summary>Content</details>`,
		`<tg-math-block>E = mc^2</tg-math-block>`,
		`<tg-thinking>Thinking...</tg-thinking>`,
	}, "\n")
}

func mustMarshalJSON(t *testing.T, v any) map[string]any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal JSON: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("unmarshal JSON: %v", err)
	}
	return body
}

func assertJSONField(t *testing.T, body map[string]any, key string, want any) {
	t.Helper()
	got, ok := body[key]
	if !ok {
		t.Fatalf("missing JSON field %q in %#v", key, body)
	}
	if got != want {
		t.Fatalf("JSON field %q = %#v, want %#v", key, got, want)
	}
}

func assertNoJSONField(t *testing.T, body map[string]any, key string) {
	t.Helper()
	if _, ok := body[key]; ok {
		t.Fatalf("unexpected JSON field %q in %#v", key, body)
	}
}
