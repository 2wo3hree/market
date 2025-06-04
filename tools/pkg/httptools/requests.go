package httptools

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"

	errors "github.com/market/tools/pkg/helpers"
)

// JsonResponse represents JSON response
type JsonResponse struct {
	Data  any   `json:"data,omitempty"`
	Error error `json:"error,omitempty"`
}

// HasError проверяет наличие ошибки в ответе
func (re *JsonResponse) HasError() bool {
	return re.Error != nil
}

const (
	defaultRequestTimeout = time.Second * 30
)

// CreateGetRequest
func CreateGetRequest(reqUrl string, params url.Values) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, reqUrl, nil)
	if err != nil {
		return nil, err
	}

	if params != nil {
		req.URL.RawQuery = params.Encode()
	}

	return req, nil
}

// CreatePostJsonRequest
func CreatePostJsonRequest(reqUrl string, reqBody io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodPost, reqUrl, reqBody)
	if err != nil {
		return nil, err
	}

	if reqBody != nil {
		req.Header.Add("Content-Type", "application/json")
	}

	return req, nil
}

// func SendPostJsonRequest(method, reqUrl string, params url.Values, reqBody io.Reader, response any) error {
// SendGetJsonRequest отправляет запрос с таймаутом по умолчанию
func SendGetJsonRequest[T any](reqUrl string, params url.Values, response *T) error {
	return SendGetJsonRequestWithTimeout(reqUrl, params, defaultRequestTimeout, response)
}

// SendGetJsonRequestWithTimeout отправляет запрос с указанием таймаута
func SendGetJsonRequestWithTimeout[T any](reqUrl string, params url.Values, timeout time.Duration, response *T) error {

	req, err := CreateGetRequest(reqUrl, params)
	if err != nil {
		return errors.Wrap("can't init request object", err)
	}

	if timeout == 0 {
		timeout = defaultRequestTimeout
	}
	client := http.Client{
		Timeout: timeout,
	}

	resp, err := client.Do(req)
	if err != nil {
		return errors.Wrap("send request error", err)
	}
	defer resp.Body.Close()

	return ReadJsonResponse(resp, &response)
}

// func SendPostJsonRequest(method, reqUrl string, params url.Values, reqBody io.Reader, response any) error {

// SendPostJsonRequest отправляет HTTP запрос в json формате и ожидает получить в ответ json структуру
func SendPostJsonRequest[T any](reqUrl string, reqBody io.Reader, response *T) error {
	return SendPostJsonRequestWithTimeout(reqUrl, reqBody, defaultRequestTimeout, response)
}

// SendPostJsonRequestWithTimeout отправляет запрос с указанием таймаута
func SendPostJsonRequestWithTimeout[T any](reqUrl string, reqBody io.Reader, timeout time.Duration, response *T) error {

	req, err := CreatePostJsonRequest(reqUrl, reqBody)
	if err != nil {
		return errors.Wrap("can't init request object", err)
	}

	if timeout == 0 {
		timeout = defaultRequestTimeout
	}
	client := http.Client{
		Timeout: timeout,
	}

	resp, err := client.Do(req)
	if err != nil {
		return errors.Wrap("send request error", err)
	}
	defer resp.Body.Close()

	return ReadJsonResponse(resp, &response)
}

// ReadJsonResponse преобразует ответ сервера в структуру
func ReadJsonResponse[T any](resp *http.Response, response *T) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Wrap("read response error", err)
	}

	var jsonResponse JsonResponse
	if err = json.Unmarshal(body, &jsonResponse); err != nil {
		return errors.Wrap("unmarshal json response error", err)
	}
	if jsonResponse.HasError() {
		return jsonResponse.Error
	}

	if err = errors.ConvertStructs(jsonResponse.Data, &response); err != nil {
		return errors.Wrap("parse response error", err)
	}

	return nil
}
