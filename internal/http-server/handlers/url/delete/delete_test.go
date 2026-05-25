package delete_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/trqvel/url-shortener/internal/http-server/handlers/url/delete"
	"github.com/trqvel/url-shortener/internal/http-server/handlers/url/delete/mocks"
	"github.com/trqvel/url-shortener/internal/lib/api/response"
	"github.com/trqvel/url-shortener/internal/lib/logger/handlers/slogdiscard"
	"github.com/trqvel/url-shortener/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestDeleteHandler(t *testing.T) {
	cases := []struct {
		name      string
		alias     string
		mockError error
		respError string
		status    int
	}{
		{
			name:   "Success",
			alias:  "test_alias",
			status: http.StatusOK,
		},
		{
			name:      "Empty alias",
			alias:     "",
			respError: "invalid request",
			status:    http.StatusBadRequest,
		},
		{
			name:      "URL not found",
			alias:     "not_exists",
			mockError: storage.ErrURLNotFound,
			respError: "url not found",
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
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			urlDeleterMock := mocks.NewURLDeleter(t)

			if tc.alias != "" {
				urlDeleterMock.On("DeleteURL", tc.alias).
					Return(tc.mockError).
					Once()
			}

			handler := delete.New(slogdiscard.NewDiscardLogger(), urlDeleterMock)

			req, err := http.NewRequest(http.MethodDelete, "/"+tc.alias, nil)
			require.NoError(t, err)

			rr := httptest.NewRecorder()
			if tc.alias == "" {
				handler.ServeHTTP(rr, req)
			} else {
				r := chi.NewRouter()
				r.Delete("/{alias}", handler)
				r.ServeHTTP(rr, req)
			}

			require.Equal(t, tc.status, rr.Code)

			var resp response.Response
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))

			require.Equal(t, tc.respError, resp.Error)
		})
	}
}
