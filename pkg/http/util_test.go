package http

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var requestURL = "https://example.com"

func TestGetURLWithQuery(t *testing.T) {
	tokenParam := struct {
		Token string `json:"token"`
		AppID string `json:"app_id"`
		ID    int64  `json:"id"`
	}{
		Token: "token",
		AppID: "appid",
		ID:    6,
	}
	u, err := GetURLWithQuery(requestURL, &tokenParam)
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com?app_id=appid&id=6&token=token", u)
}

func TestStructToURLValues(t *testing.T) {
	{
		type Include struct {
			Name string `json:"name"`
		}
		type Req struct {
			Include `json:"<<"`
			Age     int `json:"age"`
		}

		req := &Req{
			Include: Include{
				Name: "wiki",
			},
			Age: 1,
		}
		query, err := StructToURLValues(req)
		assert.NoError(t, err)
		assert.Equal(t, "wiki", query.Get("name"))
		assert.Equal(t, "1", query.Get("age"))
	}

	{
		type Include struct {
			Name string `json:"name"`
		}
		type Req struct {
			*Include `json:"<<"`
			Age      int `json:"age"`
		}

		req := &Req{
			Include: &Include{
				Name: "nick",
			},
			Age: 2,
		}
		query, err := StructToURLValues(req)
		assert.NoError(t, err)
		assert.Equal(t, "nick", query.Get("name"))
		assert.Equal(t, "2", query.Get("age"))
	}

	{
		type Include struct {
			Name string `json:"name"`
		}
		type Req struct {
			*Include `json:"include,>>"`
			Age      int `json:"age"`
		}

		req := &Req{
			Include: &Include{
				Name: "nick",
			},
			Age: 2,
		}
		query, err := StructToURLValues(req)
		assert.NoError(t, err)
		assert.Equal(t, `{"name":"nick"}`, query.Get("include"))
		assert.Equal(t, "2", query.Get("age"))
	}
}
