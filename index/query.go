package index

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
)

func QueryDoc(es *elasticsearch.Client, file string) {
	jsonData, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatalf("Error reading file: %s", err)
		return
	}
	fileName := filepath.Base(file)
	filePath := strings.Split(fileName, "_")
	if !strings.Contains(filePath[1], "query.json") {
		fmt.Println(filePath[1])
		return
	}
	res, err := es.Search(es.Search.WithIndex(filePath[0]),
		es.Search.WithBody(strings.NewReader(string(jsonData))), es.Search.WithPretty())
	if err != nil {
		log.Fatalf("err: %v", err)
		return
	}
	fmt.Println(res)
}
