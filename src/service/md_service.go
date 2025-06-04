package service

import (
	"bytes"
	"io"
	"mime/multipart"
	"pikachin/markdown/dataform"
	"pikachin/markdown/repository"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type MarkdownServiceInterface interface {
	Render(input []byte) (string, error)
	UploadMd(*multipart.FileHeader) error
	GetAllMd() ([]dataform.MdNameForm, error)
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

func (markdown *MarkdownService) UploadMd(file_header *multipart.FileHeader) error {
	file, err := file_header.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	form := dataform.UploadMdForm{
		Filename: file_header.Filename,
		Content:  content,
	}

	_, err = markdown.repository.Upload(&form)
	return err
}

func (markdown *MarkdownService) GetAllMd() ([]dataform.MdNameForm, error) {
	return markdown.repository.ListAllMd()
}
