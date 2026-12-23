// Copyright (C) 2026 R. S. Doiel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
package osf

import (
	"strings"
	"testing"

	"github.com/rsdoiel/fountain"
)

// titleFields reads String() back with fountain and returns "Key=value"
// for the title page, failing if title page text leaked into the script.
func titleFields(t *testing.T, doc *OpenScreenplay, leak string) []string {
	t.Helper()
	screenplay, err := fountain.Parse([]byte(doc.String()))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range screenplay.Elements {
		if strings.Contains(e.Content, leak) {
			t.Errorf("title page text read as %s: %q", e.TypeName(), e.Content)
		}
	}
	var got []string
	for _, e := range screenplay.TitlePage {
		got = append(got, e.Name+"="+e.Content)
	}
	return got
}

// The title page has to be written with Fountain keys, taken from each
// paragraph's bookmark. Paragraphs without a known bookmark become Notes.
func TestTitlePageReadsBackAsTitlePage(t *testing.T) {
	para := func(bookmark, text string) *Para {
		return &Para{Bookmark: bookmark, Text: []*Text{{InnerText: text}}}
	}
	doc := &OpenScreenplay{
		TitlePage: &TitlePage{Para: []*Para{
			para("Title", "Big Fish"), para("", "Written by"), para("", "  "), para("Author", "Jane Doe"),
			para("Draft", "2018-01-01"), para("Contact", "ACME\n1234 5th Avenue"), para("Bookmark", "Keep me"),
		}},
		Paragraphs: &Paragraphs{Para: []*Para{{Style: &Style{BaseStyleName: SceneHeadingType}, Text: []*Text{{InnerText: "INT. A - DAY"}}}}},
	}
	want := []string{
		"Title=Big Fish", "Notes=Written by\nKeep me", "Author=Jane Doe",
		"Draft date=2018-01-01", "Contact=ACME\n1234 5th Avenue",
	}
	got := titleFields(t, doc, "Jane Doe")
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

// Every Fountain key survives a trip through OSF, Notes included.
func TestTitlePageSurvivesRoundTrip(t *testing.T) {
	src := "Title: T\nCredit: by\nAuthor: A\nSource: S\nStory by: B\nDraft date: D\nCopyright: C\nContact: X\nNotes: N\n\nINT. A - DAY\n"
	doc, _ := convert(t, src)
	got := titleFields(t, doc, "N:")
	want := "Title=T|Credit=by|Author=A|Source=S|Story by=B|Draft date=D|Copyright=C|Contact=X|Notes=N"
	if strings.Join(got, "|") != want {
		t.Errorf("\n got %q\nwant %q", strings.Join(got, "|"), want)
	}
}
