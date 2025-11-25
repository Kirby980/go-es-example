package index

import (
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"
)

func DeleteDoc(es *elasticsearch.Client, file, docID string) {
	res, err := es.Delete(file, docID, es.Delete.WithPretty(), es.Delete.WithRefresh("wait_for"))
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)
}
