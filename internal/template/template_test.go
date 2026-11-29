package template

import (
	"testing"

	"github.com/jlpdeveloper/resume-builder/internal/schema"
)

func TestStandardContainsPresentationSettingsOnly(t *testing.T) {
	standard, err := Standard()
	if err != nil {
		t.Fatal(err)
	}
	if standard.Envelope.Kind != schema.KindTemplate || standard.Envelope.ID != "standard" {
		t.Fatalf("unexpected template envelope: %+v", standard.Envelope)
	}
	if standard.Page.Width <= 0 || standard.Page.Height <= 0 || standard.Fonts.Regular == "" {
		t.Fatalf("missing page or font settings: %+v", standard)
	}
	if standard.Header.Align != "left" || standard.Header.Compact == nil || !*standard.Header.Compact {
		t.Fatalf("expected left-aligned compact header: %+v", standard.Header)
	}
	if standard.Headings.Rule == nil || !*standard.Headings.Rule || standard.Colors.Heading != "#1F4E79" {
		t.Fatalf("expected blue ruled headings: %+v", standard.Headings)
	}
	if standard.Footer.Name == nil || !*standard.Footer.Name || standard.Footer.Page == nil || !*standard.Footer.Page {
		t.Fatalf("expected candidate name and page-number footer: %+v", standard.Footer)
	}
	if standard.PageBreaks.PageLimit != 2 {
		t.Fatalf("expected standard page limit 2, got %d", standard.PageBreaks.PageLimit)
	}
	if standard.PageBreaks.CompactCertifications != nil {
		t.Fatalf("compact certifications should remain disabled by default: %+v", standard.PageBreaks)
	}
	if standard.Sizes.Headline != 12 || standard.Colors.Headline != "#1F4E79" || standard.Header.HeadlineAlign != "left" {
		t.Fatalf("unexpected headline settings: sizes=%+v colors=%+v header=%+v", standard.Sizes, standard.Colors, standard.Header)
	}
	if standard.Spacing.Line != 0.6 || standard.Spacing.Section != 6 || standard.Spacing.HeadlineGap != 1.5 || standard.Spacing.EntryGap != 3.5 || standard.Spacing.ImpactGap != 0 || standard.Spacing.RoleGap != 1.5 || standard.Spacing.BulletGap != 0.5 {
		t.Fatalf("unexpected standard spacing settings: %+v", standard.Spacing)
	}
}

func TestParseCompactCertificationOption(t *testing.T) {
	data := []byte("schema: resume/v1\nkind: template\nid: compact\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\npageBreaks:\n  compactCertifications: true\n")
	template, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if template.PageBreaks.CompactCertifications == nil || !*template.PageBreaks.CompactCertifications {
		t.Fatalf("compact certification option was not parsed: %+v", template.PageBreaks)
	}
}

func TestParseRejectsResumeContent(t *testing.T) {
	data := []byte("schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nemployment: []\n")
	if _, err := Parse(data); err == nil {
		t.Fatal("expected content fields to be rejected in a template")
	}
}

func TestParseRejectsWrongKindAndInvalidSettings(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
	}{
		{
			name: "wrong kind",
			data: "schema: resume/v1\nkind: profile\nid: standard\n",
		},
		{
			name: "bad color",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\ncolors:\n  heading: blue\n",
		},
		{
			name: "negative page limit",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\npageBreaks:\n  pageLimit: -1\n",
		},
		{
			name: "negative entry spacing",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\nspacing:\n  entryGap: -1\n",
		},
		{
			name: "negative impact spacing",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\nspacing:\n  impactGap: -1\n",
		},
		{
			name: "invalid headline color",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\ncolors:\n  headline: blue\n",
		},
		{
			name: "negative headline size",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\nsizes:\n  headline: -1\n",
		},
		{
			name: "negative headline spacing",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\nspacing:\n  headlineGap: -1\n",
		},
		{
			name: "invalid headline alignment",
			data: "schema: resume/v1\nkind: template\nid: standard\npage:\n  width: 216\n  height: 279\nfonts:\n  regular: ResumeSans\n  bold: ResumeSans\nheaderLayout:\n  headlineAlign: justified\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Parse([]byte(test.data)); err == nil {
				t.Fatal("expected template parse to fail")
			}
		})
	}
}
