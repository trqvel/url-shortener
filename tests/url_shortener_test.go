package tests

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/stretchr/testify/require"

	"github.com/trqvel/url-shortener/internal/http-server/handlers/redirect"
	"github.com/trqvel/url-shortener/internal/http-server/handlers/url/delete"
	"github.com/trqvel/url-shortener/internal/http-server/handlers/url/save"
	"github.com/trqvel/url-shortener/internal/lib/api"
	"github.com/trqvel/url-shortener/internal/lib/logger/handlers/slogdiscard"
	"github.com/trqvel/url-shortener/internal/lib/random"
	"github.com/trqvel/url-shortener/internal/storage/sqlite"
)

func TestURLShortener_HappyPath(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	e := httpexpect.Default(t, ts.URL)

	e.POST("/url").
		WithJSON(save.Request{
			URL:   gofakeit.URL(),
			Alias: random.NewRandomString(6),
		}).
		WithBasicAuth("admin", "password").
		Expect().
		Status(http.StatusOK).
		JSON().Object().
		ContainsKey("alias")
}

func TestURLShortener_SaveRedirectRemove(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	testCases := []struct {
		name   string
		url    string
		alias  string
		error  string
		status int
	}{
		{
			name:   "Valid URL",
			url:    gofakeit.URL(),
			alias:  gofakeit.Word() + gofakeit.Word(),
			status: http.StatusOK,
		},
		{
			name:   "Invalid URL",
			url:    "invalid_url",
			alias:  gofakeit.Word(),
			error:  "field URL is not a valid URL",
			status: http.StatusBadRequest,
		},
		{
			name:   "Empty Alias",
			url:    gofakeit.URL(),
			alias:  "",
			status: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			e := httpexpect.Default(t, ts.URL)

			// Save
			resp := e.POST("/url").
				WithJSON(save.Request{
					URL:   tc.url,
					Alias: tc.alias,
				}).
				WithBasicAuth("admin", "password").
				Expect().Status(tc.status).
				JSON().Object()

			if tc.error != "" {
				resp.NotContainsKey("alias")

				resp.Value("error").String().IsEqual(tc.error)

				return
			}

			alias := tc.alias

			if tc.alias != "" {
				resp.Value("alias").String().IsEqual(tc.alias)
			} else {
				resp.Value("alias").String().NotEmpty()

				alias = resp.Value("alias").String().Raw()
			}

			// Redirect
			testRedirect(t, ts.URL, alias, tc.url)

			// Remove
			reqDel := e.DELETE("/url/"+alias).WithBasicAuth(
				"admin",
				"password",
			).Expect().Status(http.StatusOK).JSON().Object()
			reqDel.Value("status").String().IsEqual("OK")

			// Redirect again
			testRedirectNotFound(t, ts.URL, alias)
		})
	}
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	log := slogdiscard.NewDiscardLogger()

	store, err := sqlite.New(filepath.Join(t.TempDir(), "storage.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, store.Close())
	})

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Route("/url", func(r chi.Router) {
		r.Use(middleware.BasicAuth("github.com/trqvel/url-shortener", map[string]string{
			"admin": "password",
		}))

		r.Post("/", save.New(log, store))
		r.Delete("/{alias}", delete.New(log, store))
	})
	router.Get("/{alias}", redirect.New(log, store))

	return httptest.NewServer(router)
}

func testRedirect(t *testing.T, baseURL string, alias string, urlToRedirect string) {
	t.Helper()

	redirectedToURL, err := api.GetRedirect(baseURL + "/" + alias)
	require.NoError(t, err)

	require.Equal(t, urlToRedirect, redirectedToURL)
}

func testRedirectNotFound(t *testing.T, baseURL string, alias string) {
	t.Helper()

	_, err := api.GetRedirect(baseURL + "/" + alias)
	require.ErrorIs(t, err, api.ErrInvalidStatusCode)
}
