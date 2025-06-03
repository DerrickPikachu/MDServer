package service

import (
	"bytes"
	"pikachin/markdown/repository"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type MarkdownServiceInterface interface {
	Render(input []byte) (string, error)
}

type MarkdownService struct {
	md         goldmark.Markdown
	repository repository.Repository
}

func NewMarkdownService(repo repository.Repository) *MarkdownService {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.DefinitionList,
			extension.Footnote,
		),
	)
	return &MarkdownService{
		md:         md,
		repository: repo,
	}
}

func (markdown *MarkdownService) Render(input []byte) (string, error) {
	var buf bytes.Buffer
	if err := markdown.md.Convert(input, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
