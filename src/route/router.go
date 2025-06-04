package route

import (
	"pikachin/markdown/controller"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	md_controller controller.MarkdownControllerInterface,
) *gin.Engine {
	r := gin.Default()

	r.GET("/test_md/:id", md_controller.RenderMdToHTML)
	r.POST("/upload_md", md_controller.ReceiveMdFile)
	r.GET("/list", md_controller.ListMd)

	return r
}
