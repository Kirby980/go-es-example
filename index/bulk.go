package index

import (
	"fmt"
	"io/ioutil"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
)

func BulkDoc(es *elasticsearch.Client, file string) {
	jsonData, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatalf("Error reading file: %s", err)
		return
	}
	res, err := es.Bulk(strings.NewReader(string(jsonData)), es.Bulk.WithPretty(), es.Bulk.WithRefresh("true"))
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)

}
