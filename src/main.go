package main

import (
	"pikachin/markdown/controller"
	"pikachin/markdown/repository"
	"pikachin/markdown/route"
	"pikachin/markdown/service"
)

func main() {
	md_repository := repository.NewMdRepository()
	md_service := service.NewMarkdownService(md_repository)
	html_service := service.NewHTMLService()
	md_controller := controller.NewMarkdownController(md_service, html_service)
	route.NewRouter(md_controller).Run(":80")

	// input, err := os.ReadFile("Test.md")
	// if err != nil {
	// 	panic(err)
	// }

	// html, err := md_service.Render(input)
	// fmt.Println(html)

	// reader := text.NewReader(input)
	// doc := md.Parser().Parse(reader)

	// doc.Dump(input, 0)
	// fmt.Println(doc.Kind())
	// for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
	// 	fmt.Println(node.Kind())
	// }

	// fmt.Println(buf.String())
}
