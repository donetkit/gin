package gin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShouldBindWithValid(t *testing.T) {
	type payload struct {
		Link  string `json:"link" valid:"Required;Url"`
		Count int    `json:"count"`
	}
	for _, tc := range []struct {
		name    string
		body    string
		wantErr bool
	}{
		{"valid", `{"link":"https://example.com/docs","count":3}`, false},
		{"missing required field", `{}`, true},
		{"invalid URL", `{"link":"invalid"}`, true},
		{"malformed JSON", `{"link":`, true},
		{"invalid field type", `{"link":"https://example.com/docs","count":"invalid"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			c.Request.Header.Set("Content-Type", MIMEJSON)
			var got payload
			err := c.ShouldBindWithValid(&got)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, payload{Link: "https://example.com/docs", Count: 3}, got)
			}
			require.False(t, c.IsAborted())
		})
	}
}

func TestShouldBindWithValidNestedParts(t *testing.T) {
	type part struct {
		Name string `json:"name" valid:"Required"`
	}
	type upload struct {
		Parts []*part `json:"parts" valid:"Required"`
	}
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{`{"parts":[null]}`, false},
		{`{"parts":[{}]}`, false},
		{`{"parts":[]}`, false},
		{`{"parts":[{"name":"one"}]}`, true},
	} {
		c, _ := CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		c.Request.Header.Set("Content-Type", MIMEJSON)
		var got upload
		err := c.ShouldBindWithValid(&got)
		require.Equal(t, tc.valid, err == nil, tc.body)
	}
}
