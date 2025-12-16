package config

import (
	"crypto/tls"
	"log"
	"net/http"
	"time"

	"github.com/Kirby980/go-es/client"
	"github.com/Kirby980/go-es/config"
	"github.com/elastic/go-elasticsearch/v9"
)

func NewESClient() (*elasticsearch.Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{"https://localhost:9200"},
		Username:  "elastic",
		Password:  "123456",
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // 跳过证书验证（仅开发环境使用）
			},
		},
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	res, err := client.Info()
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	log.Println("✅ Connected to Elasticsearch")
	return client, nil
}

var ES = NewGOESClient()

func NewGOESClient() *client.Client {
	esClient, err := client.New(config.WithAddresses("https://localhost:9200"),
		config.WithAuth("elastic", "123456"),
		config.WithTransport(true),
		config.WithTimeout(10*time.Second))
	if err != nil {
		panic("连接错误")
	}
	return esClient
}
