package redirect_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/trqvel/url-shortener/internal/http-server/handlers/redirect"
	"github.com/trqvel/url-shortener/internal/http-server/handlers/redirect/mocks"
	"github.com/trqvel/url-shortener/internal/lib/api/response"
	"github.com/trqvel/url-shortener/internal/lib/logger/handlers/slogdiscard"
	"github.com/trqvel/url-shortener/internal/storage"
)

func TestRedirectHandler(t *testing.T) {
	cases := []struct {
		name      string
		alias     string
		url       string
		respError string
		mockError error
		status    int
	}{
		{
			name:   "Success",
			alias:  "test_alias",
			url:    "https://www.google.com/",
			status: http.StatusFound,
		},
		{
			name:      "URL not found",
			alias:     "not_exists",
			mockError: storage.ErrURLNotFound,
			respError: "not found",
			status:    http.StatusNotFound,
		},
		{
			name:      "Internal error",
			alias:     "internal_err",
			mockError: errors.New("unexpected error"),
			respError: "internal error",
			status:    http.StatusInternalServerError,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			urlGetterMock := mocks.NewURLGetter(t)

			urlGetterMock.On("GetURL", tc.alias).
				Return(tc.url, tc.mockError).Once()

			r := chi.NewRouter()
			r.Get("/{alias}", redirect.New(slogdiscard.NewDiscardLogger(), urlGetterMock))

			req, err := http.NewRequest(http.MethodGet, "/"+tc.alias, nil)
			require.NoError(t, err)

			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			require.Equal(t, tc.status, rr.Code)

			if tc.status == http.StatusFound {
				require.Equal(t, tc.url, rr.Header().Get("Location"))
				return
			}

			var resp response.Response
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
			require.Equal(t, tc.respError, resp.Error)
		})
	}
}
