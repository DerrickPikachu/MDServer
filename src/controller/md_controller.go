package controller

import (
	"bytes"
	"html/template"
	"net/http"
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
	page, err := template.ParseFiles("test.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "Error parsing html template")
		return
	}
	var out bytes.Buffer
	page.Execute(&out, nil)

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, out.String())
}
