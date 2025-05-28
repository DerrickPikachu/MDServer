package service

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type MarkdownServiceInterface interface {
	Render(input []byte) (string, error)
}

type MarkdownService struct {
	Md goldmark.Markdown
}

func NewMarkdownService() *MarkdownService {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.DefinitionList,
			extension.Footnote,
		),
	)
	return &MarkdownService{
		Md: md,
	}
}

func (markdown *MarkdownService) Render(input []byte) (string, error) {
	var buf bytes.Buffer
	if err := markdown.Md.Convert(input, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
