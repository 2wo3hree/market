package httptools

import (
	"fmt"
	"io"
	"net/url"

	"go.uber.org/zap"
)

// HttpAdapter адаптер для взаимодействия по http протоколу
type HttpAdapter struct {
	address string
	logger  *zap.Logger
}

// NewHttpAdapter конструктор адаптера
func NewHttpAdapter(address string, logger *zap.Logger) *HttpAdapter {
	return &HttpAdapter{
		address: address,
		logger:  logger,
	}
}

// sendGetRequest отправляет GET запрос в сервис
func (a *HttpAdapter) sendGetRequest(module, urlpath, repoCode string, params url.Values, response any) error {
	// добавляем параметры в запрос
	if params == nil {
		params = url.Values{}
	}
	params["repo_code"] = []string{repoCode}

	reqUrl := fmt.Sprintf("%s/%s/%s", a.address, module, urlpath)
	return SendGetJsonRequest(reqUrl, params, &response)
}

// sendPostRequest отправляет POST запрос в  сервис
func (a *HttpAdapter) sendPostRequest(module, urlpath string, params url.Values, reqBody io.Reader,
	response any) error {

	reqUrl := fmt.Sprintf("%s/%s/%s?%s", a.address, module, urlpath, params.Encode())

	return SendPostJsonRequest(reqUrl, reqBody, &response)
}
