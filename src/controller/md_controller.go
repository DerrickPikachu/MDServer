package controller

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"pikachin/markdown/dataform"
	"pikachin/markdown/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MarkdownControllerInterface interface {
	RenderMdToHTML(c *gin.Context)
	ReceiveMdFile(c *gin.Context)
	ListMd(c *gin.Context)
}

type MarkdownController struct {
	MdService   service.MarkdownServiceInterface
	HTMLService service.HTMLServiceInterface
}

func NewMarkdownController(
	md_service service.MarkdownServiceInterface,
	html_service service.HTMLServiceInterface,
) *MarkdownController {
	return &MarkdownController{
		MdService:   md_service,
		HTMLService: html_service,
	}
}

func (controller *MarkdownController) RenderMdToHTML(c *gin.Context) {
	// file, err := os.ReadFile("Test.md")
	// if err != nil {
	// 	c.String(http.StatusInternalServerError, "Error reading markdown file")
	// 	return
	// }
	id := c.Param("id")
	md_file, err := controller.MdService.GetMdFromId(id)
	if err != nil {
		log.Printf("md for id %s not found. %s\n", id, err)
		c.String(http.StatusNotFound, "file not found")
	}

	md_html, err := controller.MdService.Render(md_file.Content)
	html_content, err := controller.HTMLService.EmbedPage(md_html)

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html_content)
}

func (controller *MarkdownController) ReceiveMdFile(c *gin.Context) {
	// Debug
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.String(http.StatusInternalServerError, "%v", err)
		return
	}

	log.Println("=== Raw Request Body ===")
	log.Println(string(bodyBytes))

	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	// Debug end

	file, err := c.FormFile("file")
	if err != nil {
		log.Printf("file not found: %v\n", err)
		c.String(http.StatusInternalServerError, "file not found")
		return
	}

	if controller.MdService.UploadMd(file) != nil {
		log.Println("upload new file failed")
		c.String(http.StatusInternalServerError, "upload failed")
	}

	c.String(http.StatusCreated, "")
}

func (controller *MarkdownController) ListMd(c *gin.Context) {
	page, page_err := strconv.Atoi(c.Query("page"))
	if page_err != nil {
		page = 0 // default value
	}
	search := c.Query("search")

	var md_list []dataform.MdTitleHTMLForm
	var err error
	if search != "" {
		md_list, err = controller.MdService.SearchMd(search, page)
	} else {
		md_list, err = controller.MdService.GetPagedMd(page, 5)
	}
	if err != nil {
		log.Println("request whole md list fail")
		c.String(http.StatusInternalServerError, "request whole md list fail")
	}

	html_content, err := controller.HTMLService.EmbedList(md_list)
	if err != nil {
		log.Println("rendering html fail")
		c.String(http.StatusInternalServerError, "rendering html fail")
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html_content)
}
