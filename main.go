package main

import (
	"flag"
	"fmt"
	"go-es-example/config"
	goes "go-es-example/index/go-es"
)

func main() {
	typeStr := flag.String("type", "", "文档还是索引")
	operate := flag.String("operation", "", "操作类型")
	filePath := flag.String("file", "", "json 文件路径或者索引名称")
	docID := flag.String("docID", "", "docID信息")
	flag.Parse()
	_, err := config.NewESClient()
	if err != nil {
		panic(err)
	}
	fmt.Println(*typeStr, *operate, *filePath, *docID)
	switch *typeStr {
	case "doc":
		switch *operate {
		case "bulk":
			//index.BulkDoc(es, *filePath)
			goes.BulkDoc()
		case "create":
			//index.CreateDoc(es, *filePath, *docID)
			goes.CreateDoc()
		case "get":
			//index.QueryDoc(es, *filePath)
			goes.QueryDoc()
		case "update":
			//index.UpdateDoc(es, *filePath, *docID)
			goes.UpdateDoc()
		case "delete":
			//index.DeleteDoc(es, *filePath, *docID)
			goes.DeleteDoc()
		default:
			panic("无效的操作类型")
		}
	case "index":
		switch *operate {
		case "create":
			//indices.CreateIndices(es, *filePath)
			goes.CreateIndices()
		case "get":
			//indices.QueryIndices(es, *filePath)
			goes.QueryIndices()
		case "delete":
			goes.DeleteIndices()
			//indices.DeleteIndices(es, *filePath)
		case "update":
			//indices.UpdateIndices(es, *filePath)
			goes.UpdateIndices()
		default:
			panic("无效的操作类型")
		}
	default:
		panic("无效的类型")
	}
}
