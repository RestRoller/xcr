package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=2", nil)
	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	require.Equal(t, http.StatusOK, responseRecorder.Code)
	assert.NotEmpty(t, responseRecorder.Body)
}

func TestCafeNegative(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		wantCode int
	}{
		{
			name:     "empty city",
			url:      "/cafe",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "invalid city",
			url:      "/cafe?city=spb",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "count is not a number",
			url:      "/cafe?city=moscow&count=abc",
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)
			responseRecorder := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(responseRecorder, req)

			assert.Equal(t, tt.wantCode, responseRecorder.Code)
		})
	}
}

func TestCafeCount(t *testing.T) {
	totalMoscow := len(cafeList["moscow"])
	totalTula := len(cafeList["tula"])

	tests := []struct {
		name      string
		city      string
		count     string
		wantCount int
	}{
		{
			name:      "count=1 in Moscow",
			city:      "moscow",
			count:     "1",
			wantCount: 1,
		},
		{
			name:      "count=2 in Moscow",
			city:      "moscow",
			count:     "2",
			wantCount: 2,
		},
		{
			name:      "count=4 in Moscow",
			city:      "moscow",
			count:     "4",
			wantCount: min(4, totalMoscow),
		},
		{
			name:      "count=100 in Moscow",
			city:      "moscow",
			count:     "100",
			wantCount: totalMoscow,
		},
		{
			name:      "count=2 in Tula",
			city:      "tula",
			count:     "2",
			wantCount: min(2, totalTula),
		},
		{
			name:      "count not specified in Moscow",
			city:      "moscow",
			count:     "",
			wantCount: totalMoscow,
		},
		{
			name:      "count=0 in Moscow",
			city:      "moscow",
			count:     "0",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/cafe?city=" + tt.city
			if tt.count != "" {
				url += "&count=" + tt.count
			}

			req := httptest.NewRequest("GET", url, nil)
			responseRecorder := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(responseRecorder, req)

			require.Equal(t, http.StatusOK, responseRecorder.Code)

			body := strings.TrimSpace(responseRecorder.Body.String())

			if tt.wantCount == 0 {
				assert.Empty(t, body)
			} else {
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, tt.wantCount)
			}
		})
	}
}

func TestCafeSearch(t *testing.T) {
	tests := []struct {
		name      string
		search    string
		wantCount int
	}{
		{
			name:      "search=фасоль",
			search:    "фасоль",
			wantCount: 0,
		},
		{
			name:      "search=кофе",
			search:    "кофе",
			wantCount: 2,
		},
		{
			name:      "search=вилка",
			search:    "вилка",
			wantCount: 1,
		},
		{
			name:      "search=КОФЕ",
			search:    "КОФЕ",
			wantCount: 2,
		},
		{
			name:      "search=Коф",
			search:    "Коф",
			wantCount: 2,
		},
		{
			name:      "search=завтрак",
			search:    "завтрак",
			wantCount: 1,
		},
		{
			name:      "search=студент",
			search:    "студент",
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+tt.search, nil)
			responseRecorder := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(responseRecorder, req)

			require.Equal(t, http.StatusOK, responseRecorder.Code)

			body := strings.TrimSpace(responseRecorder.Body.String())

			if tt.wantCount == 0 {
				assert.Empty(t, body)
			} else {
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, tt.wantCount)

				searchLower := strings.ToLower(tt.search)
				for _, cafe := range cafes {
					cafeTrimmed := strings.TrimSpace(cafe)
					cafeLower := strings.ToLower(cafeTrimmed)
					assert.True(t, strings.Contains(cafeLower, searchLower),
						"Кафе '%s' должно содержать '%s'", cafeTrimmed, tt.search)
				}
			}
		})
	}
}
