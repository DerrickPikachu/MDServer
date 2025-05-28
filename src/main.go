package main

import (
	"fmt"
	"os"
	"pikachin/markdown/service"
)

func main() {
	md_service := service.NewMarkdownService()
	input, err := os.ReadFile("Test.md")
	if err != nil {
		panic(err)
	}

	html, err := md_service.Render(input)
	fmt.Println(html)

	// reader := text.NewReader(input)
	// doc := md.Parser().Parse(reader)

	// doc.Dump(input, 0)
	// fmt.Println(doc.Kind())
	// for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
	// 	fmt.Println(node.Kind())
	// }

	// fmt.Println(buf.String())
}
