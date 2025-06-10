package service

import (
	"bytes"
	"html/template"
	"pikachin/markdown/dataform"
)

type HTMLServiceInterface interface {
	EmbedPage(string) (string, error)
	EmbedList([]dataform.MdTitleHTMLForm) (string, error)
}

type HTMLService struct {
	PagePath string
	ListPath string
}

func NewHTMLService() *HTMLService {
	page := "html_template/page.html"
	list := "html_template/list.html"
	return &HTMLService{
		PagePath: page,
		ListPath: list,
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

func (html *HTMLService) EmbedList(md_list []dataform.MdTitleHTMLForm) (string, error) {
	page, err := template.ParseFiles(html.ListPath)
	if err != nil {
		return "", err
	}

	var out bytes.Buffer
	err = page.Execute(&out, md_list)
	if err != nil {
		return "", err
	}

	return out.String(), nil
}
