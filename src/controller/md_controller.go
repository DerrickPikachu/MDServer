package controller

import (
	"bytes"
	"html/template"
	"net/http"
	"os"
	"pikachin/markdown/service"

	"github.com/gin-gonic/gin"
)

type MarkdownControllerInterface interface {
	RenderMdToHTML(c *gin.Context)
}

type MarkdownController struct {
	MdService service.MarkdownServiceInterface
}

func NewMarkdownController(md_service service.MarkdownServiceInterface) *MarkdownController {
	return &MarkdownController{
		MdService: md_service,
	}
}

func (controller *MarkdownController) RenderMdToHTML(c *gin.Context) {
	file, err := os.ReadFile("Test.md")
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading markdown file")
		return
	}

	html, err := controller.MdService.Render(file)

	page, err := template.ParseFiles("html_template/page.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "Error parsing html template")
		return
	}
	var out bytes.Buffer
	page.Execute(&out, template.HTML(html))

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, out.String())
}
