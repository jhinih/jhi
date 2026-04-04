package elasticSearchUtils

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/elastic/go-elasticsearch/v9"
	"strings"
)

func Get(client *elasticsearch.Client, index string, id string) (map[string]interface{}, error) {
	// 获取数据
	getResp, err := client.Get(index, id)
	if err != nil {

		return nil, err
	}
	defer getResp.Body.Close()

	if getResp.StatusCode == 404 {
		// 返回空，不报错
		return nil, nil
	}

	if getResp.IsError() {

		return nil, errors.New("获取数据失败")
	}

	var r map[string]interface{}
	if err := json.NewDecoder(getResp.Body).Decode(&r); err != nil {

		return nil, err
	}

	return r["_source"].(map[string]interface{}), nil
}

func Update(client *elasticsearch.Client, index string, id string, bodyJson map[string]interface{}) (err error) {
	// 创建数据
	body, err := json.Marshal(
		map[string]interface{}{
			"doc":           bodyJson,
			"doc_as_upsert": true,
		})
	if err != nil {

		return
	}
	updateResp, err := client.Update(index, id, bytes.NewReader(body))
	if err != nil {

		return
	}
	defer updateResp.Body.Close()

	if updateResp.IsError() {

		return
	}

	var r map[string]interface{}
	if err = json.NewDecoder(updateResp.Body).Decode(&r); err != nil {

		return
	}

	return
}

func Search(client *elasticsearch.Client, index string, query string) (map[string]interface{}, error) {
	search, err := client.Search(
		client.Search.WithIndex(index),
		client.Search.WithBody(strings.NewReader(query)),
	)
	if err != nil {

		return nil, err
	}
	defer search.Body.Close()

	if search.IsError() {

		return nil, err
	}

	var r map[string]interface{}
	if err = json.NewDecoder(search.Body).Decode(&r); err != nil {

		return nil, err
	}
	return r, nil
}
