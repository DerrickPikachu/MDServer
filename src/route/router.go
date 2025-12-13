package route

import (
	"pikachin/markdown/controller"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	md_controller controller.MarkdownControllerInterface,
) *gin.Engine {
	r := gin.Default()

	r.GET("/md/:id", md_controller.RenderMdToHTML)
	r.GET("/list", md_controller.ListMd)
	r.POST("/upload_md", md_controller.ReceiveMdFile)

	r.GET("/mcp/retrieve_md_with_id/:id", md_controller.MCPRetrieveMdWithId)
	r.GET("/mcp/retrieve_md_with_name/:name", md_controller.MCPRetrieveMdWithName)
	r.GET("/mcp/search", md_controller.MCPSearchMd)

	return r
}
