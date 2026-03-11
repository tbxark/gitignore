package gi

import (
	"strings"

	"github.com/tbxark/gitignore/pkg/gitignore"
)

func Generate(tags []string) (string, error) {
	templates, err := gitignore.Resolve(tags)
	if err != nil {
		return "", err
	}

	return mergeContents(templates), nil
}

func ParseTags(args []string) []string {
	tags := make([]string, 0, len(args))
	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			tags = append(tags, part)
		}
	}
	return tags
}

func ListTags() []string {
	return gitignore.ListTags()
}

func mergeContents(templates []gitignore.Template) string {
	var builder strings.Builder
	for index, template := range templates {
		if index > 0 && !strings.HasSuffix(builder.String(), "\n") {
			builder.WriteByte('\n')
		}
		if index > 0 {
			builder.WriteByte('\n')
		}
		builder.WriteString(template.Contents)
		if !strings.HasSuffix(template.Contents, "\n") {
			builder.WriteByte('\n')
		}
	}
	return builder.String()
}
