package index

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/esapi"
)

func CreateDoc(es *elasticsearch.Client, file, docID string) {
	jsonData, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatalf("Error reading file: %s", err)
		return
	}
	fileName := filepath.Base(file)
	filePath := strings.Split(fileName, "_")
	if !strings.Contains(filePath[1], "create.json") {
		fmt.Println(filePath[1])
		return
	}
	var res *esapi.Response
	if docID != "" {
		res, err = es.Create(filePath[0], docID, strings.NewReader(string(jsonData)), es.Create.WithRefresh("true"), es.Create.WithPretty())
	} else {
		// es.Index 存在则更新，不存在则创建
		res, err = es.Index(filePath[0], strings.NewReader(string(jsonData)), es.Index.WithRefresh("true"))
	}
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)
}
