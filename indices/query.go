package indices

import (
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"
)

func QueryIndices(es *elasticsearch.Client, name ...string) {
	res, err := es.Indices.Get(name)
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)
}
