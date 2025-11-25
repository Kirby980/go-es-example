package indices

import (
	_ "embed"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
)

func CreateIndices(es *elasticsearch.Client, file string) {
	jsonData, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatalf("Error reading file: %s", err)
	}
	fileName := filepath.Base(file)
	filePath := strings.Split(fileName, "_")
	if !strings.Contains(filePath[1], "create.json") {
		fmt.Println(filePath[1])
		return
	}
	response, err := es.Indices.Create(filePath[0], es.Indices.Create.WithBody(strings.NewReader(string(jsonData))), es.Indices.Create.WithPretty())
	if err != nil {
		log.Fatalf("Error creating index: %s", err)
		return
	}
	if response.StatusCode != 200 {
		log.Fatalf("statuscode: %d,err: %v", response.StatusCode, response)
		return
	}
	fmt.Println(response)
}
