package osf

import (
	"strings"
	"testing"

	"github.com/rsdoiel/fountain"
)

// fadeIn4Doc is the shape of a document.xml written by Fade In 4 and later
// (Fade In 5.0.15 on 2026-11-29): version="40", and each paragraph's type in
// <style basestyle="..."/> rather than basestylename. Scene headings carry
// bold="1" on their text run.
const fadeIn4Doc = `<?xml version="1.0" encoding="UTF-8"?>
<document type="Open Screenplay Format document" version="40">
  <info uuid="00000000-0000-0000-0000-000000000000" pagecount="1"/>
  <paragraphs>
    <para>
      <style basestyle="Transition"/>
      <text>FADE IN:</text>
    </para>
    <para>
      <style basestyle="Scene Heading"/>
      <text bold="1">ΕΞΩ. ΔΡΟΜΟΣ ΧΩΡΙΟΥ - ΜΕΡΑ</text>
    </para>
    <para>
      <style basestyle="Action"/>
      <text>Ένας σκύλος κοιμάται.</text>
    </para>
    <para>
      <style basestyle="Character"/>
      <text>ΓΙΑΝΝΗΣ</text>
    </para>
    <para>
      <style basestyle="Parenthetical"/>
      <text>(σιγά)</text>
    </para>
    <para>
      <style basestyle="Dialogue"/>
      <text>Καλημέρα.</text>
    </para>
    <para>
      <style basestyle="Scene Heading"/>
      <text bold="1">INT. HOUSE - NIGHT</text>
    </para>
    <para>
      <style basestyle="Character"/>
      <text>JOHN</text>
    </para>
    <para>
      <style basestyle="Dialogue"/>
      <text>Good night.</text>
    </para>
  </paragraphs>
</document>`

// TestStyleBase: basestylename wins, basestyle is the fallback, nil is "".
func TestStyleBase(t *testing.T) {
	for _, c := range []struct {
		name  string
		style *Style
		want  string
	}{
		{"basestylename (OSF 2.0, older Fade In)", &Style{BaseStyleName: ActionType}, ActionType},
		{"basestyle (Fade In 4 and later)", &Style{BaseStyle: CharacterType}, CharacterType},
		{"both set", &Style{BaseStyleName: ActionType, BaseStyle: CharacterType}, ActionType},
		{"neither", &Style{}, ""},
		{"nil", nil, ""},
	} {
		if got := c.style.Base(); got != c.want {
			t.Errorf("%s: expected %q, got %q", c.name, c.want, got)
		}
	}
}

// TestParseFadeIn4BaseStyle: a Fade In 4 document keeps its paragraph
// types through Parse and String, so Fountain reads them back.
func TestParseFadeIn4BaseStyle(t *testing.T) {
	doc, err := Parse([]byte(fadeIn4Doc))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Paragraphs == nil || len(doc.Paragraphs.Para) != 9 {
		t.Fatalf("expected 9 paragraphs, got %+v", doc.Paragraphs)
	}
	if got := doc.Paragraphs.Para[1].Style.Base(); got != SceneHeadingType {
		t.Fatalf("paragraph 2: expected %q, got %q", SceneHeadingType, got)
	}
	txt := doc.String()
	for _, want := range []string{
		".ΕΞΩ. ΔΡΟΜΟΣ ΧΩΡΙΟΥ - ΜΕΡΑ\n\n",
		"INT. HOUSE - NIGHT\n\n",
		"ΓΙΑΝΝΗΣ\n(σιγά)\nΚαλημέρα.\n\n",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("expected %q in:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "**") {
		t.Errorf("bold scene headings must not become **emphasis**:\n%s", txt)
	}

	screenplay, err := fountain.Parse([]byte(txt))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, elem := range screenplay.Elements {
		// fountain reads "FADE IN:" as a Scene Heading of its own; count
		// only the two headings of the document.
		if elem.TypeName() == "Scene Heading" && strings.TrimSpace(elem.Content) == "FADE IN:" {
			continue
		}
		counts[elem.TypeName()]++
	}
	for typeName, want := range map[string]int{
		"Scene Heading": 2,
		"Action":        1,
		"Character":     2,
		"Parenthetical": 1,
		"Dialogue":      2,
	} {
		if counts[typeName] != want {
			t.Errorf("fountain read %d %s elements, expected %d (all: %v)", counts[typeName], typeName, want, counts)
		}
	}
}

// TestParaStylesFadeIn4: the base style table also applies when the type
// comes from basestyle, and heading-like elements drop emphasis markup.
func TestParaStylesFadeIn4(t *testing.T) {
	for _, c := range []struct {
		style string
		text  Text
		want  string
	}{
		{SceneHeadingType, Text{InnerText: "ext. road - day", Bold: BoldStyle}, "EXT. ROAD - DAY\n\n"},
		{SceneHeadingType, Text{InnerText: "ΕΣΩ. ΣΠΙΤΙ", Bold: BoldStyle}, ".ΕΣΩ. ΣΠΙΤΙ\n\n"},
		{SceneHeadingType, Text{InnerText: ".already forced"}, ".ALREADY FORCED\n\n"},
		{SceneHeadingType, Text{InnerText: "i/e. car - day"}, "I/E. CAR - DAY\n\n"},
		{CharacterType, Text{InnerText: "Jane", Italic: ItalicStyle}, "JANE\n"},
		{TransitionType, Text{InnerText: "cut to:", Underline: UnderlineStyle}, "CUT TO:\n\n"},
		{ActionType, Text{InnerText: "She runs.", Bold: BoldStyle}, "**She runs.**\n\n"},
	} {
		para := &Para{Style: &Style{BaseStyle: c.style}, Text: []*Text{&c.text}}
		if got := para.String(); got != c.want {
			t.Errorf("%s %q: expected %q, got %q", c.style, c.text.InnerText, c.want, got)
		}
	}
}
