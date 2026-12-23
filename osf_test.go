// Copyright (C) 2021-2026 R. S. Doiel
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

// osf is a package for working with Open Screenplay Format 1.2 and 2.0 XML documents.
//
// @author R. S. Doiel, <rsdoiel@gmail.com>
package osf

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"testing"

	// 3rd Party packagess
	"gopkg.in/yaml.v3"
)

var (
	expectedDocs map[string][]byte
)

func TestToString(t *testing.T) {
	expected := "Hello World!"
	text := new(Text)
	text.InnerText = expected
	result := text.String()
	if expected != result {
		t.Errorf("expected (*Text.InnerText) %q, got %q for %T", expected, result, text)
	}

	expected = expected + "\n"
	para := new(Para)
	para.Text = append(para.Text, text)
	result = para.String()
	if (expected) != result {
		t.Errorf("expected %q, got %q for %T", expected, result, para)
	}
	paragraphs := new(Paragraphs)
	paragraphs.Para = append(paragraphs.Para, para)
	result = paragraphs.String()
	if (expected) != result {
		t.Errorf("expected %q, got %q for %T", expected, result, paragraphs)
	}
	titlePage := new(TitlePage)
	titlePage.Para = paragraphs.Para
	result = titlePage.String()
	// A paragraph without a bookmark is written under Notes.
	if "Notes: "+expected+"\n" != result {
		t.Errorf("expected %q, got %q for %T", expected, result, titlePage)
	}
	doc := new(OpenScreenplay)
	doc.TitlePage = titlePage
	doc.Paragraphs = paragraphs
	expected = fmt.Sprintf("Notes: %s\n%s", expected, expected)
	result = doc.String()
	if expected != result {
		t.Errorf("expected %q, got %q for %T", expected, result, doc)
	}
}

func TestToYAML(t *testing.T) {
	screenplay, err := ParseFile(path.Join("testdata", "Screenplay_Sample.osf"))
	if err != nil {
		t.Error(err)
	}
	buf := bytes.NewBuffer([]byte{})
	encoder := yaml.NewEncoder(buf)
	encoder.SetIndent(2)
	err = encoder.Encode(screenplay)
	if err != nil {
		t.Error(err)
	}
}

func TestMain(m *testing.M) {
	// Setup everything, process flags, etc.
	os.Exit(m.Run())
}
