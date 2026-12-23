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
)

// TestFromFountainCentered: a centered "> text <" line is Action aligned
// to the center, without its markers, and reads back as centered.
func TestFromFountainCentered(t *testing.T) {
	doc, _ := convert(t, "INT. A - DAY\n\n> THE END <\n")
	if n := len(doc.Paragraphs.Para); n != 2 {
		t.Fatalf("expected 2 paragraphs, got %d", n)
	}
	para := doc.Paragraphs.Para[1]
	if para.Style.BaseStyleName != ActionType || para.Style.Align != "center" {
		t.Errorf("got style %q align %q, want Action center", para.Style.BaseStyleName, para.Style.Align)
	}
	if got := strings.TrimSpace(para.Text[0].InnerText); got != "THE END" {
		t.Errorf("got text %q", got)
	}
	if got := doc.Paragraphs.String(); !strings.Contains(got, "> THE END <") {
		t.Errorf("centering lost on the way back: %q", got)
	}
}
