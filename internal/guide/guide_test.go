package guide

import (
	"reflect"
	"strings"
	"testing"
)

func TestTopics(t *testing.T) {
	want := []string{
		"start",
		"project-structure",
		"configuration",
		"chapters",
		"headings",
		"paragraphs",
		"figures",
		"tables",
		"equations",
		"citations",
		"bibliography",
		"appendices",
		"formatting",
		"validation",
		"export",
		"submission",
		"compilation-errors",
		"fonts",
		"missing-references",
		"updating",
		"localization",
		"preview",
	}
	if got := Topics(); !reflect.DeepEqual(got, want) {
		t.Errorf("Topics() = %v, want %v", got, want)
	}
}

func TestRenderEveryTopic(t *testing.T) {
	for _, lang := range []string{"en", "vi"} {
		for _, topic := range Topics() {
			body, ok := Render(topic, lang)
			if !ok {
				t.Errorf("Render(%q, %q): topic not found", topic, lang)
				continue
			}
			if strings.TrimSpace(body) == "" {
				t.Errorf("Render(%q, %q): empty body", topic, lang)
			}
		}
	}
}

func TestRenderUnknownTopic(t *testing.T) {
	for _, lang := range []string{"en", "vi"} {
		if body, ok := Render("no-such-topic", lang); ok || body != "" {
			t.Errorf("Render(%q, %q) = (%q, %v), want (%q, false)", "no-such-topic", lang, body, ok, "")
		}
	}
}

func TestRenderVietnameseStartDiffersFromEnglish(t *testing.T) {
	en, enOK := Render("start", "en")
	vi, viOK := Render("start", "vi")
	if !enOK || !viOK {
		t.Fatalf("Render start: enOK=%v viOK=%v", enOK, viOK)
	}
	if en == vi {
		t.Errorf("Vietnamese start section is identical to English")
	}
	if !strings.Contains(vi, "Bắt đầu") {
		t.Errorf("Vietnamese start section should contain Vietnamese text, got:\n%s", vi)
	}
}
