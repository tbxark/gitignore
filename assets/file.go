package assets

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// {
// 	"jboss4": {
// 		"key": "jboss4",
// 		"name": "JBoss4",
// 		"contents": "\n### JBoss4 ###\n# gitignore for JBoss v4 projects\n\n\/server\/all\/data\n\/server\/all\/log\n\/server\/all\/tmp\n\/server\/all\/work\n\/server\/default\/data\n\/server\/default\/log\n\/server\/default\/tmp\n\/server\/default\/work\n\/server\/minimal\/data\n\/server\/minimal\/log\n\/server\/minimal\/tmp\n\/server\/minimal\/work\n\n# Note:\n# there may be other directories that contain *.xml.failed or *.war.failed files\n\/server\/default\/deploy\/*.xml.failed\n\/server\/default\/deploy\/*.war.failed\n",
// 		"fileName": "JBoss4.gitignore"
// 	},
// 	"extjs": {
// 		"key": "extjs",
// 		"name": "ExtJs",
// 		"contents": "\n### ExtJs ###\n.architect\nbootstrap.css\nbootstrap.js\nbootstrap.json\nbootstrap.jsonp\nbuild\/\nclassic.json\nclassic.jsonp\next\/\nmodern.json\nmodern.jsonp\nresources\/sass\/.sass-cache\/\nresources\/.arch-internal-preview.css\n.arch-internal-preview.css\n",
// 		"fileName": "ExtJs.gitignore"
// 	}
// 	...
// }

//go:embed gitignore.json
var gitignoreJSON []byte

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
		if err := json.Unmarshal(gitignoreJSON, &raw); err != nil {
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
