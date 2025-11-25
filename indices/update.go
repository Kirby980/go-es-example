package indices

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
)

func UpdateIndices(es *elasticsearch.Client, file string) {
	jsonDate, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatal(err)
		return
	}
	fileName := filepath.Base(file)
	filePath := strings.Split(fileName, "_")
	name := filePath[:1]
	res, err := es.Indices.PutMapping(name, strings.NewReader(string(jsonDate)), es.Indices.PutMapping.WithPretty())
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(res)

}
