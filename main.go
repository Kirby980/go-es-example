package main

import (
	"flag"
	"fmt"
	"test/es/config"
	index "test/es/index"
	indices "test/es/indices"
)

func main() {
	typeStr := flag.String("type", "", "文档还是索引")
	operate := flag.String("operation", "", "操作类型")
	filePath := flag.String("file", "", "json 文件路径或者索引名称")
	docID := flag.String("docID", "", "docID信息")
	flag.Parse()
	es, err := config.NewESClient()
	if err != nil {
		panic(err)
	}
	fmt.Println(*typeStr, *operate, *filePath, *docID)
	switch *typeStr {
	case "doc":
		switch *operate {
		case "bulk":
			index.BulkDoc(es, *filePath)
		case "create":
			index.CreateDoc(es, *filePath, *docID)
		case "get":
			index.QueryDoc(es, *filePath)
		case "update":
			index.UpdateDoc(es, *filePath, *docID)
		case "delete":
			index.DeleteDoc(es, *filePath, *docID)
		default:
			panic("无效的操作类型")
		}
	case "index":
		switch *operate {
		case "create":
			indices.CreateIndices(es, *filePath)
		case "get":
			indices.QueryIndices(es, *filePath)
		case "delete":
			indices.DeleteIndices(es, *filePath)
		case "update":
			indices.UpdateIndices(es, *filePath)
		default:
			panic("无效的操作类型")
		}
	default:
		panic("无效的类型")
	}
}
