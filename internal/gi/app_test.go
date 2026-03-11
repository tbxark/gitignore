package gi

import (
	"strings"
	"testing"
)

func TestGenerateOutputsMergedTemplates(t *testing.T) {
	output, err := Generate([]string{"go", "node"})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if !strings.Contains(output, "### Go ###") {
		t.Fatalf("expected Go template in output")
	}
	if !strings.Contains(output, "### Node ###") {
		t.Fatalf("expected Node template in output")
	}
}

func TestGenerateRejectsUnknownTag(t *testing.T) {
	_, err := Generate([]string{"unknown-tag"})
	if err == nil {
		t.Fatal("expected error for unknown tag")
	}
}

func TestParseTagsSplitsAndTrims(t *testing.T) {
	tags := ParseTags([]string{"go,node", "  rust  ", ",", "GO"})
	if len(tags) != 4 {
		t.Fatalf("expected 4 tags, got %d", len(tags))
	}
	if tags[0] != "go" || tags[1] != "node" || tags[2] != "rust" || tags[3] != "GO" {
		t.Fatalf("unexpected tags: %#v", tags)
	}
}

func TestListTagsContainsKnownKeys(t *testing.T) {
	tags := ListTags()
	if len(tags) == 0 {
		t.Fatal("expected non-empty tags")
	}
	foundGo := false
	for _, tag := range tags {
		if tag == "go" {
			foundGo = true
			break
		}
	}
	if !foundGo {
		t.Fatal("expected go in tags")
	}
}
