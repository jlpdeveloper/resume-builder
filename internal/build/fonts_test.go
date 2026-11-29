package build

import (
	"bytes"
	"testing"
)

func TestFontFamilyResolvesAllFaces(t *testing.T) {
	for _, name := range []string{"Roboto", "ResumeSans"} {
		faces, ok := fontFamily(name)
		if !ok {
			t.Fatalf("font family %q was not resolved", name)
		}
		styles := []struct {
			name string
			data []byte
		}{
			{name: "regular", data: faces.regular},
			{name: "bold", data: faces.bold},
			{name: "italic", data: faces.italic},
			{name: "bold italic", data: faces.boldItalic},
		}
		for i, style := range styles {
			if len(style.data) == 0 {
				t.Errorf("font family %q has no %s face", name, style.name)
			}
			for _, other := range styles[i+1:] {
				if bytes.Equal(style.data, other.data) {
					t.Errorf("font family %q maps %s and %s to the same face", name, style.name, other.name)
				}
			}
		}
	}
}
