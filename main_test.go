package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, len(cafeList["moscow"]))},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET",
			fmt.Sprintf("/cafe?count=%d&city=moscow", v.count),
			nil,
		)

		handler.ServeHTTP(response, req)

		var resSliceLen int

		resString := strings.TrimSpace(response.Body.String())
		if resString == "" {
			resSliceLen = 0
		} else {
			resSliceLen = len(strings.Split(resString, ","))
		}

		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.want, resSliceLen)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search  string
		wantCnt int
	}{
		{search: "фасоль", wantCnt: 0},
		{search: "кофе", wantCnt: 2},
		{search: "вилка", wantCnt: 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET",
			fmt.Sprintf("/cafe?city=moscow&search=%s", v.search),
			nil,
		)

		handler.ServeHTTP(response, req)

		reqString := strings.TrimSpace(response.Body.String())
		reqResSlice := strings.Split(reqString, ",")

		var resCnt = 0

		for _, v1 := range reqResSlice {
			strToLower := strings.ToLower(v1)
			searchToLower := strings.ToLower(v.search)

			if strings.Contains(strToLower, searchToLower) {
				resCnt++
			}
		}

		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.wantCnt, resCnt)
	}
}
