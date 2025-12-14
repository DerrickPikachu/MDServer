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
	MCPRetrieveMdWithId(c *gin.Context)
	MCPRetrieveMdWithName(c *gin.Context)
	MCPSearchMd(c *gin.Context)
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
	id := c.Param("id")
	md_file, err := controller.MdService.GetMdFromId(id)
	if err != nil {
		log.Printf("md for id %s not found. %s\n", id, err)
		c.String(http.StatusNotFound, "file not found")
		return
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
		md_list, err = controller.MdService.SearchMdWithPage(search, page)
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

func (controller *MarkdownController) MCPRetrieveMdWithId(c *gin.Context) {
	id := c.Param("id")
	md_file, err := controller.MdService.GetMdFromId(id)
	if err != nil {
		log.Printf("md for id %s not found. %s\n", id, err)
		c.String(http.StatusNotFound, "file not found")
		return
	}

	c.Header("Content-Type", "text; charset=utf-8")
	c.JSON(http.StatusOK, md_file)
}

func (controller *MarkdownController) MCPRetrieveMdWithName(c *gin.Context) {
	name := c.Param("name")

	md_files, err := controller.MdService.GetMdFromName(name)
	if err != nil || len(md_files) == 0 {
		log.Printf("md for name %s not found. %s\n", name, err)
		c.String(http.StatusNotFound, "file not found")
		return
	}

	c.Header("Content-Type", "text; charset=utf-8")
	c.JSON(http.StatusOK, md_files)
}

func (controller *MarkdownController) MCPSearchMd(c *gin.Context) {
	search := c.Query("search")
	if search == "" {
		log.Printf("the search field is empty, reject the request")
		c.String(http.StatusNotFound, "search field is empty")
	}

	md_list, err := controller.MdService.SearchMd(search)
	if err != nil {
		log.Printf("Search fail, no matched")
		c.String(http.StatusNotFound, "No md matched")
		return
	}

	c.Header("Content-Type", "text; charset=utf-8")
	c.JSON(http.StatusOK, md_list)
}
