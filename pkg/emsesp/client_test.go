package emsesp

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClientBaseURL(t *testing.T) {
	tests := []struct {
		baseURL string
		want    string
	}{
		{"http://ems-esp.local", "http://ems-esp.local"},
		{"http://ems-esp.local/", "http://ems-esp.local"},
		{"https://ems-esp.local", "https://ems-esp.local"},
		{"http://10.10.50.127:8080/", "http://10.10.50.127:8080"},
		{"http://ems-esp.local/prefix/", "http://ems-esp.local/prefix"},
	}
	for _, tt := range tests {
		t.Run(tt.baseURL, func(t *testing.T) {
			c, err := NewClient(tt.baseURL)
			require.NoError(t, err)
			assert.Equal(t, tt.want, c.baseURL.String())
		})
	}
}

func TestNewClientErrors(t *testing.T) {
	tests := []struct {
		baseURL string
		want    error
	}{
		{"http://ems esp", ErrInvalidBaseURL},
		{"", ErrInvalidScheme},
		{"10.10.50.127", ErrInvalidScheme},
		{"ems-esp.local:8080", ErrInvalidScheme},
		{"ftp://ems-esp.local", ErrInvalidScheme},
		{"http://", ErrMissingHost},
		{"http:///path", ErrMissingHost},
	}
	for _, tt := range tests {
		t.Run(tt.baseURL, func(t *testing.T) {
			c, err := NewClient(tt.baseURL)
			require.ErrorIs(t, err, tt.want)
			assert.Nil(t, c)
		})
	}

	t.Run("invalid base URL wraps parse error", func(t *testing.T) {
		_, err := NewClient("http://ems esp")
		var urlErr *url.Error
		assert.ErrorAs(t, err, &urlErr)
	})

	t.Run("message includes value", func(t *testing.T) {
		_, err := NewClient("ftp://ems-esp.local")
		assert.EqualError(t, err, `emsesp: URL scheme must be http or https, got "ftp"`)
	})
}

func TestNewClientDefaults(t *testing.T) {
	c, err := NewClient("http://ems-esp.local")
	require.NoError(t, err)

	require.NotNil(t, c.httpClient)
	assert.NotSame(t, http.DefaultClient, c.httpClient)
	assert.Equal(t, 10*time.Second, c.httpClient.Timeout)
	assert.Empty(t, c.token)
	assert.Empty(t, c.username)
	assert.Empty(t, c.password)
}

func TestNewClientOptions(t *testing.T) {
	t.Run("WithHTTPClient", func(t *testing.T) {
		hc := &http.Client{Timeout: time.Minute}
		c, err := NewClient("http://ems-esp.local", WithHTTPClient(hc))
		require.NoError(t, err)
		assert.Same(t, hc, c.httpClient)
	})

	t.Run("WithToken", func(t *testing.T) {
		c, err := NewClient("http://ems-esp.local", WithToken("secret"))
		require.NoError(t, err)
		assert.Equal(t, "secret", c.token)
	})

	t.Run("WithBasicAuth", func(t *testing.T) {
		c, err := NewClient("http://ems-esp.local", WithBasicAuth("user", "pass"))
		require.NoError(t, err)
		assert.Equal(t, "user", c.username)
		assert.Equal(t, "pass", c.password)
	})
}
