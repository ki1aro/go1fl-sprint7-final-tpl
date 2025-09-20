package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	countTest := 0
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count  int
		expect int
	}{
		{count: 0, expect: 0},
		{count: 1, expect: 1},
		{count: 2, expect: 2},
		{count: 100, expect: len(cafeList["moscow"])},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&count="+strconv.Itoa(v.count), nil)
		handler.ServeHTTP(response, req)

		resBody := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		if !slices.Contains(resBody, "") {
			countTest = len(resBody)
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.expect, countTest)
	}
}

func TestCafeSearch(t *testing.T) {
	var trimSpaceResBody string
	var sExpect int
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search      string
		expectCount int
	}{
		{search: "фасоль", expectCount: 0},
		{search: "кофе", expectCount: 2},
		{search: "вилка", expectCount: 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+v.search, nil)
		handler.ServeHTTP(response, req)

		trimSpaceResBody = strings.TrimSpace(response.Body.String())
		resBody := strings.Split(trimSpaceResBody, ",")
		if !slices.Contains(resBody, "") {
			sExpect = len(resBody)
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.expectCount, sExpect)
	}
}
