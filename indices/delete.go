package indices

import (
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"
)

func DeleteIndices(es *elasticsearch.Client, name ...string) {
	res, err := es.Indices.Delete(name)
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)
}
