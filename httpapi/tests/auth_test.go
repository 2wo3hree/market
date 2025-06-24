package tests

import (
	"httpapi/internal/dto"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v6"
	jsoniter "github.com/json-iterator/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// WARN: run this tests only on empty db
func TestCreateUpdateUser(t *testing.T) {
	client := http.Client{}

	testCreateData := []struct {
		name       string
		user       dto.UserRequest
		wantStatus int
	}{
		{"with correct data 1", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "euioui@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 2", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "hdhu@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 3", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "kxjbkxb@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 4", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "oeui@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 5", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "wiuehah@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 6", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "thttth@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 7", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "ntnhtn@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 8", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "vmxbmw@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 9", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "qjkxkx@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 10", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "bxmkxb@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
	}

	for _, tt := range testCreateData {
		body, _ := jsoniter.Marshal(tt.user)
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/")
		req, _ := http.NewRequest(http.MethodPut, reqURL.String(), strings.NewReader(string(body)))

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}
	testUpdateData := []struct {
		name       string
		id         int
		user       dto.UserRequest
		wantStatus int
	}{
		{"update with correct data 1", 1, dto.UserRequest{"", "", true, 9008889988, true, 0, false, "yfgp@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 2", 2, dto.UserRequest{"", "", false, 9999999999, true, 0, false, "cfygcy@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 3", 3, dto.UserRequest{"", "", false, 9008889988, false, 0, false, "pyfgp@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 4", 4, dto.UserRequest{"", "", false, 9008889988, true, 0, true, "idhuihd@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 5", 5, dto.UserRequest{"", "", false, 9008889988, true, 0, false, "dtidht@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 6", 6, dto.UserRequest{"", "", false, 9008889988, true, 0, false, "ndhtn@yandex.ru", false, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 7", 7, dto.UserRequest{"", "", false, 9008889988, true, 0, false, "xbmkk@yandex.ru", true, "pwd", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 8", 8, dto.UserRequest{"", "", false, 9008889988, true, 0, false, "qjxkbq@yandex.ru", true, "password", "some another address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 9", 9, dto.UserRequest{"", "", false, 9008889988, true, 0, false, "pyfy@yandex.ru", true, "password", "some address", "sam", "Mitchel", "", "Jones"}, 200},
		{"update with correct data 10", 10, dto.UserRequest{"", "", false, 9008889988, true, 0, false, "kmxbxm@yandex.ru", true, "password", "some address", "mitch", "Sam", "Nickolas", "Met"}, 200},
	}

	for _, tt := range testUpdateData {
		body, _ := jsoniter.Marshal(tt.user)
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/" + strconv.Itoa(tt.id))
		req, _ := http.NewRequest(http.MethodPut, reqURL.String(), strings.NewReader(string(body)))

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}
}

func TestCreateItemDeleteUser(t *testing.T) {
	client := http.Client{}

	testCreateData := []struct {
		name       string
		user       dto.UserRequest
		wantStatus int
	}{
		{"with correct data 1", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 2", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 3", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 4", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 5", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 6", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 7", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 8", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 9", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with correct data 10", dto.UserRequest{gofakeit.UUID(), "type", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
	}

	for _, tt := range testCreateData {
		body, _ := jsoniter.Marshal(tt.user)
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/")
		req, _ := http.NewRequest(http.MethodPut, reqURL.String(), strings.NewReader(string(body)))

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}

	testItemData := []struct {
		name       string
		id         int
		wantStatus int
	}{
		{"get user 0", 0, 400},
		{"get user 1", 1, 200},
		{"get user 2", 2, 200},
		{"get user 3", 3, 200},
		{"get user 4", 4, 200},
		{"get user 5", 5, 200},
		{"get user 6", 6, 200},
		{"get user 7", 7, 200},
		{"get user 8", 8, 200},
		{"get user 9", 9, 200},
		{"get user 10", 10, 200},
		{"get user 11", 88888, 404},
	}
	for _, tt := range testItemData {
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/" + strconv.Itoa(tt.id))
		req, _ := http.NewRequest(http.MethodGet, reqURL.String(), nil)

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}

	testDeleteData := []struct {
		name       string
		id         int
		wantStatus int
	}{
		{"delete user 0", 0, 400},
		{"delete user 1", 1, 200},
		{"delete user 2", 2, 200},
		{"delete user 3", 3, 200},
		{"delete user 4", 4, 200},
		{"delete user 5", 5, 200},
		{"delete user 6", 6, 200},
		{"delete user 7", 7, 200},
		{"delete user 8", 8, 200},
		{"delete user 9", 9, 200},
		{"delete user 10", 10, 200},
		{"delete user 11", 8888888, 404},
	}
	for _, tt := range testDeleteData {
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/" + strconv.Itoa(tt.id))
		req, _ := http.NewRequest(http.MethodDelete, reqURL.String(), nil)

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}
}

func TestCreateUserWithWrongData(t *testing.T) {
	client := http.Client{}

	testData := []struct {
		name       string
		user       dto.UserRequest
		wantStatus int
	}{
		{"with empty Phone1", dto.UserRequest{"", "", gofakeit.Bool(), 0, gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 400},
		{"with uncorrect Phone1", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(1, 8999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 400},
		{"with uncorrect Phone2", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(1, 8999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 400},
		{"with empty Email", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000001, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(900000000, 9999999999)), gofakeit.Bool(), "", gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 400},
		{"with empty Password", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), "", gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 400},
		{"with empty Address", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), "", gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with empty Username", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, "", gofakeit.FirstName(), gofakeit.MiddleName(), gofakeit.LastName()}, 400},
		{"with empty Firstname", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), "", gofakeit.MiddleName(), gofakeit.LastName()}, 200},
		{"with empty Lastname", dto.UserRequest{"", "", gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), int64(gofakeit.Number(9000000000, 9999999999)), gofakeit.Bool(), gofakeit.Email(), gofakeit.Bool(), gofakeit.Password(true, true, true, false, false, 20), gofakeit.Address().Address, gofakeit.Username(), gofakeit.FirstName(), gofakeit.MiddleName(), ""}, 200},
	}

	for _, tt := range testData {
		body, _ := jsoniter.Marshal(tt.user)
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/")
		req, _ := http.NewRequest(http.MethodPut, reqURL.String(), strings.NewReader(string(body)))

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}
}

func TestSearchUser(t *testing.T) {
	client := http.Client{}

	testCreateData := []struct {
		name       string
		user       dto.UserRequest
		wantStatus int
	}{
		{"with correct data 0", dto.UserRequest{"", "", true, 9008889988, true, 0, false, "iwdhwidhwid@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 1", dto.UserRequest{"", "", false, 9999999999, true, 0, false, "widhwid@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 2", dto.UserRequest{"", "", false, 9008889988, false, 0, false, "widhgggwid@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 3", dto.UserRequest{"", "", false, 9008889988, true, 9999999999, false, "iwdyw@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 4", dto.UserRequest{"", "", false, 9008889988, true, 0, true, "wxbmwx@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 5", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "pfgpyg@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 6", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "lgcrlg@yandex.ru", false, "password", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 7", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "rfcrfgggcr@yandex.ru", true, "pwd666556343", "some address", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 8", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "fgycfgcyfgc@yandex.ru", true, "password", "bad", "mitch", "Mitchel", "", "Jones"}, 200},
		{"with correct data 9", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "ndhtndh@yandex.ru", true, "password", "some address", "Halk", "Mitchel", "", "Jones"}, 200},
		{"with correct data 10", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "idhtidht@yandex.ru", true, "password", "some address", "mitch", "Halk", "", "Jones"}, 200},
		{"with correct data 11", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "idhuidh@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "Halk", "Jones"}, 200},
		{"with correct data 12", dto.UserRequest{"", "", false, 9008889988, true, 0, false, "kxbmkbx@yandex.ru", true, "password", "some address", "mitch", "Mitchel", "", "Halk"}, 200},
		{"with correct data 13", dto.UserRequest{"euaoeuaoe", "euoeuaoeua", false, 0, true, 0, false, "", true, "", "", "", "", "", ""}, 200},
	}
	for _, tt := range testCreateData {
		body, _ := jsoniter.Marshal(tt.user)
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/")
		req, _ := http.NewRequest(http.MethodPut, reqURL.String(), strings.NewReader(string(body)))

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}

	testSearchData := []struct {
		name       string
		user       dto.SearchUsersRequest
		wantStatus int
	}{
		{"search with correct data 0", dto.SearchUsersRequest{"", "", "true", 0, "", 0, "", "", "", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 1", dto.SearchUsersRequest{"", "", "", 9999999999, "", 0, "", "", "", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 2", dto.SearchUsersRequest{"", "", "", 0, "false", 0, "", "", "", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 3", dto.SearchUsersRequest{"", "", "", 0, "", 9999999999, "", "", "", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 4", dto.SearchUsersRequest{"", "", "", 0, "", 0, "true", "", "", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 5", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "bla@yandex.ru", "", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 6", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "false", "", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 7", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "pwd", "", "", "", "", "", 10, 0}, 200},
		{"search with correct data 8", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "bad", "", "", "", "", 10, 0}, 200},
		{"search with correct data 9", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "Halk", "", "", "", 10, 0}, 200},
		{"search with correct data 10", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "", "Halk", "", "", 10, 0}, 200},
		{"search with correct data 11", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "", "", "Halk", "", 10, 0}, 200},
		{"search with correct data 12", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "", "", "", "username", 10, 0}, 200},
		{"search with wrong order by 13", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "", "", "", "Halk", 10, 0}, 500},
		{"search with zero limit 14", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "", "", "", "", 0, 0}, 400},
		{"search with correct data not in db 15", dto.SearchUsersRequest{"", "", "", 0, "", 0, "", "", "", "", "", "", "", "Hulkeeeeeeeeen", "", 10, 0}, 200},
	}
	for _, tt := range testSearchData {
		body, _ := jsoniter.Marshal(tt.user)
		reqURL, _ := url.Parse("http://localhost:8080/v1/auth/user/search")
		req, _ := http.NewRequest(http.MethodPost, reqURL.String(), strings.NewReader(string(body)))

		t.Run(tt.name, func(t *testing.T) {
			res, err := client.Do(req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.StatusCode)
		})
	}
}
