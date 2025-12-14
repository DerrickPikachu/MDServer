package service

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/url"
	"pikachin/markdown/dataform"
	"pikachin/markdown/repository"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MarkdownServiceInterface interface {
	Render(input []byte) (string, error)
	UploadMd(*multipart.FileHeader) error
	GetAllMd() ([]dataform.MdTitleHTMLForm, error)
	GetPagedMd(int, int) ([]dataform.MdTitleHTMLForm, error)
	GetMdFromId(string) (*dataform.ReturnMdForm, error)
	GetMdFromName(string) ([]dataform.ReturnMdForm, error)
	SearchMdWithPage(string, int) ([]dataform.MdTitleHTMLForm, error)
	SearchMd(string) ([]dataform.MdNameForm, error)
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
	filename, err := url.QueryUnescape(file_header.Filename)
	if err != nil {
		return err
	}

	form := dataform.UploadMdForm{
		Filename: filename,
		Content:  content,
	}

	_, err = markdown.repository.Upload(&form)
	return err
}

func (markdown *MarkdownService) GetAllMd() ([]dataform.MdTitleHTMLForm, error) {
	md_list, err := markdown.repository.ListAllMd()
	if err != nil {
		return nil, err
	}

	return markdown.ToHTMLFormList(md_list), nil
}

func (markdown *MarkdownService) GetPagedMd(
	page int,
	page_len int,
) ([]dataform.MdTitleHTMLForm, error) {
	md_list, err := markdown.repository.PaginateFindMd(page, page_len)
	if err != nil {
		return nil, err
	}

	return markdown.ToHTMLFormList(md_list), nil
}

func (markdown *MarkdownService) GetMdFromId(id string) (*dataform.ReturnMdForm, error) {
	md_id, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	query := dataform.QueryMdForm{
		Id: md_id,
	}

	md_files, err := markdown.repository.FindMd(&query)
	return &md_files[0], err // Id are all identical, so there will only have one match
}

func (markdown *MarkdownService) GetMdFromName(name string) ([]dataform.ReturnMdForm, error) {
	query := dataform.QueryMdForm{
		Filename: name,
	}
	return markdown.repository.FindMd(&query)
}

func (markdown *MarkdownService) SearchMdWithPage(query_text string, page int) ([]dataform.MdTitleHTMLForm, error) {
	md_list, err := markdown.repository.SearchMdWithPage(query_text, page)
	if err != nil {
		return nil, err
	}
	return markdown.ToHTMLFormList(md_list), nil
}

func (markdown *MarkdownService) SearchMd(query_text string) ([]dataform.MdNameForm, error) {
	return markdown.repository.SearchMd(query_text)
}

func (markdown *MarkdownService) ToHTMLFormList(md_list []dataform.MdNameForm) []dataform.MdTitleHTMLForm {
	var html_md_list []dataform.MdTitleHTMLForm
	for _, md := range md_list {
		id := md.Id.Hex()
		html_md_list = append(html_md_list, dataform.MdTitleHTMLForm{id, md.Filename})
	}
	return html_md_list
}
