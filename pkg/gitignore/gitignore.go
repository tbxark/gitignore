package gitignore

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/tbxark/gitignore/assets"
)

type Template struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	FileName string `json:"fileName"`
	Contents string `json:"contents"`
}

var (
	loadOnce       sync.Once
	loadErr        error
	templatesByKey map[string]Template
	lookupIndex    map[string]string
)

func ListTags() []string {
	mustLoad()

	tags := slices.Collect(maps.Keys(templatesByKey))
	slices.Sort(tags)
	return tags
}

func Resolve(tags []string) ([]Template, error) {
	mustLoad()

	seen := make(map[string]struct{}, len(tags))
	templates := make([]Template, 0, len(tags))
	for _, raw := range tags {
		tag := normalizeTag(raw)
		if tag == "" {
			continue
		}

		key, ok := lookupIndex[tag]
		if !ok {
			return nil, fmt.Errorf("unknown tag: %s", raw)
		}
		if _, ok := seen[key]; ok {
			continue
		}

		seen[key] = struct{}{}
		templates = append(templates, templatesByKey[key])
	}

	return templates, nil
}

func mustLoad() {
	loadOnce.Do(func() {
		raw := make(map[string]Template)
		if err := json.Unmarshal(assets.Data(), &raw); err != nil {
			loadErr = fmt.Errorf("decode embedded gitignore templates: %w", err)
			return
		}

		templatesByKey = make(map[string]Template, len(raw))
		lookupIndex = make(map[string]string, len(raw)*2)
		for key, template := range raw {
			if template.Key == "" {
				template.Key = key
			}
			templatesByKey[template.Key] = template
			lookupIndex[normalizeTag(template.Key)] = template.Key
			lookupIndex[normalizeTag(template.Name)] = template.Key
		}
	})

	if loadErr != nil {
		panic(loadErr)
	}
}

func normalizeTag(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
}
