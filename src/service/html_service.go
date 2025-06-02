package service

import (
	"bytes"
	"html/template"
)

type HTMLServiceInterface interface {
	EmbedPage(string) (string, error)
}

type HTMLService struct {
	PagePath string
}

func NewHTMLService() *HTMLService {
	page := "html_template/page.html"
	return &HTMLService{
		PagePath: page,
	}
}

func (html *HTMLService) EmbedPage(md_content string) (string, error) {
	page, err := template.ParseFiles(html.PagePath)
	if err != nil {
		return "", err
	}

	var out bytes.Buffer
	err = page.Execute(&out, template.HTML(md_content))
	if err != nil {
		return "", err
	}

	return out.String(), nil
}
