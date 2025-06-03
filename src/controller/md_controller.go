package controller

import (
	"log"
	"net/http"
	"os"
	"pikachin/markdown/service"

	"github.com/gin-gonic/gin"
)

type MarkdownControllerInterface interface {
	RenderMdToHTML(c *gin.Context)
	ReceiveMdFile(c *gin.Context)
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
	file, err := os.ReadFile("Test.md")
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading markdown file")
		return
	}

	md_html, err := controller.MdService.Render(file)
	html_content, err := controller.HTMLService.EmbedPage(md_html)

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html_content)
}

func (controller *MarkdownController) ReceiveMdFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		log.Println("file not found")
		c.String(http.StatusInternalServerError, "file not found")
		return
	}
	log.Println(file.Filename)

	c.String(http.StatusOK, "")
}
