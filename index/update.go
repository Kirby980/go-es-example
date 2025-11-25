package index

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
)

func UpdateDoc(es *elasticsearch.Client, file, docID string) {
	jsonDate, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatal(err)
		return
	}
	fileName := filepath.Base(file)
	filePath := strings.Split(fileName, "_")
	res, err := es.Update(filePath[0], docID, strings.NewReader(string(jsonDate)),
		es.Update.WithPretty(), es.Update.WithRefresh("wait_for"))
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)
}
