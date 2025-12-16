package goes

import (
	"context"
	"fmt"
	"go-es-example/config"

	"github.com/Kirby980/go-es/builder"
)

func BulkDoc() {
	resp, err := builder.NewBulkBuilder(config.ES).Index("commodity").AddDoc("112").
		Set("name", "huawei mate 60").Set("price", "100").
		AddDoc("113").Set("name", "ipone 5").Set("price", 20).Do(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp)
}

func CreateDoc() {
	resp, err := builder.NewDocumentBuilder(config.ES, "commodity").ID("111").Set("name", "magic 5").
		Set("price", 4399).
		Create(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp)
}

func QueryDoc() {

	resp, _ := builder.NewSearchBuilder(config.ES, "commodity").
		MatchPhrase("name", "iphone").Do(context.TODO())
	// resp, err := builder.NewDocumentBuilder(config.ES, "commodity").Debug().ID("112").Get(context.TODO())
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	fmt.Println(resp.PrettyJSON())
}

func UpdateDoc() {
	resp, err := builder.NewDocumentBuilder(config.ES, "commodity").ID("X0rbkJoBZaGPjXrSBmb2").Set("price", "1500").Update(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp)
}

func DeleteDoc() {
	resp, err := builder.NewDocumentBuilder(config.ES, "commodity").Debug().ID("112").Delete(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp)
}

func CreateIndices() {
	err := builder.NewIndexBuilder(config.ES, "go_es_test").AddAlias("goes", nil).Replicas(2).
		RefreshInterval("1s").
		AddProperty("name", "text", builder.WithAnalyzer("ik_smart")).
		AddProperty("author", "object",
			builder.WithSubProperties("name", "text"),
			builder.WithSubProperties("email", "keyword"),
			builder.WithSubProperties("profile", "object",
				builder.WithSubProperties("age", "integer"),
				builder.WithSubProperties("city", "keyword"),
			),
		).
		AddProperty("test", "text", builder.WithSubField("test1", "text"), builder.WithSubField("test2", "text")).
		AddProperty("description", "text", builder.WithAnalyzer("ik_smart")).Debug().Do(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("创建成功")
}

func QueryIndices() {
	resp, err := builder.NewIndexBuilder(config.ES, "go_es_test").Debug().Get(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp)
}

func UpdateIndices() {
	err := builder.NewIndexBuilder(config.ES, "go_es_test").AddProperty("price", "keyword").PutMapping(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
}

func DeleteIndices() {
	err := builder.NewIndexBuilder(config.ES, "go_es_test").Delete(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}
}
