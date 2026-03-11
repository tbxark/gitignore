package gitignore

import (
	"slices"
	"strings"
	"testing"
)

func TestListTagsContainsKnownKeys(t *testing.T) {
	tags := ListTags()
	if !slices.Contains(tags, "go") {
		t.Fatalf("expected go tag in %d tags", len(tags))
	}
	if !slices.Contains(tags, "node") {
		t.Fatalf("expected node tag in %d tags", len(tags))
	}
}

func TestResolveMatchesKeyCaseInsensitively(t *testing.T) {
	templates, err := Resolve([]string{"Go"})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if len(templates) != 1 {
		t.Fatalf("expected 1 template, got %d", len(templates))
	}
	if templates[0].Key != "go" {
		t.Fatalf("expected go template, got %q", templates[0].Key)
	}
	if !strings.Contains(templates[0].Contents, "### Go ###") {
		t.Fatalf("expected Go template contents")
	}
}

func TestResolveMatchesNameCaseInsensitively(t *testing.T) {
	templates, err := Resolve([]string{"Node"})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if len(templates) != 1 {
		t.Fatalf("expected 1 template, got %d", len(templates))
	}
	if templates[0].Key != "node" {
		t.Fatalf("expected node template, got %q", templates[0].Key)
	}
}

func TestResolveDeduplicatesAndPreservesFirstSeenOrder(t *testing.T) {
	templates, err := Resolve([]string{"go", "Node", "GO", "node"})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if len(templates) != 2 {
		t.Fatalf("expected 2 templates, got %d", len(templates))
	}
	if templates[0].Key != "go" || templates[1].Key != "node" {
		t.Fatalf("unexpected order: %q, %q", templates[0].Key, templates[1].Key)
	}
}

func TestResolveReportsUnknownTag(t *testing.T) {
	_, err := Resolve([]string{"definitely-not-real"})
	if err == nil {
		t.Fatal("expected error for unknown tag")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "definitely-not-real") {
		t.Fatalf("expected unknown tag in error, got %v", err)
	}
}
