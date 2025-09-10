package tests

import (
	"httpapi/internal/dto"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"strconv"

	jsoniter "github.com/json-iterator/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCRUDAttribute(t *testing.T) {
	client := http.Client{}

	// CREATE
	createBody := dto.AttributeRequest{
		Name:  "Тестовый атрибут",
		Value: "Значение",
	}
	body, _ := jsoniter.Marshal(createBody)
	createURL, _ := url.Parse("http://localhost:8080/v1/catalog/attribute")
	createReq, _ := http.NewRequest(http.MethodPut, createURL.String(), strings.NewReader(string(body)))
	createReq.Header.Set("Content-Type", "application/json")

	createRes, err := client.Do(createReq)
	require.NoError(t, err)
	assert.Equal(t, 200, createRes.StatusCode)

	var createResp struct {
		Item struct {
			Id    int64  `json:"id"`
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"item"`
	}
	err = jsoniter.NewDecoder(createRes.Body).Decode(&createResp)
	require.NoError(t, err)
	id := createResp.Item.Id
	createRes.Body.Close()

	// READ
	readURL, _ := url.Parse("http://localhost:8080/v1/catalog/attribute/" + strconv.FormatInt(id, 10))
	readReq, _ := http.NewRequest(http.MethodGet, readURL.String(), nil)
	readRes, err := client.Do(readReq)
	require.NoError(t, err)
	assert.Equal(t, 200, readRes.StatusCode)
	readRes.Body.Close()

	// UPDATE
	updateBody := dto.AttributeRequest{
		Name:  "Атрибут обновлён",
		Value: "Новое значение",
	}
	updateData, _ := jsoniter.Marshal(updateBody)
	updateURL, _ := url.Parse("http://localhost:8080/v1/catalog/attribute/" + strconv.FormatInt(id, 10))
	updateReq, _ := http.NewRequest(http.MethodPut, updateURL.String(), strings.NewReader(string(updateData)))
	updateReq.Header.Set("Content-Type", "application/json")
	updateRes, err := client.Do(updateReq)
	require.NoError(t, err)
	assert.Equal(t, 200, updateRes.StatusCode)
	updateRes.Body.Close()

	// SEARCH
	searchBody := `{"name":"Атрибут"}`
	searchURL, _ := url.Parse("http://localhost:8080/v1/catalog/attribute/search")
	searchReq, _ := http.NewRequest(http.MethodPost, searchURL.String(), strings.NewReader(searchBody))
	searchReq.Header.Set("Content-Type", "application/json")
	searchRes, err := client.Do(searchReq)
	require.NoError(t, err)
	assert.Equal(t, 200, searchRes.StatusCode)
	searchRes.Body.Close()

	// DELETE
	deleteURL, _ := url.Parse("http://localhost:8080/v1/catalog/attribute/" + strconv.FormatInt(id, 10))
	deleteReq, _ := http.NewRequest(http.MethodDelete, deleteURL.String(), nil)
	deleteReq.Header.Set("Content-Type", "application/json")
	deleteRes, err := client.Do(deleteReq)
	require.NoError(t, err)
	assert.Equal(t, 200, deleteRes.StatusCode)
	deleteRes.Body.Close()

}
