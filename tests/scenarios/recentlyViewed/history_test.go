package recentlyViewed

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	history "api-tests-template/internal/client/http/recentlyViewed"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	ads "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/utils"
)

func setup(t *testing.T) {
	t.Helper()
	utils.LoadEnv()
	t.Setenv("DEBUG", "false")
}

func check(t *testing.T, resp *http.Response, status int, dest any) {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, status, resp.StatusCode)
	if status == http.StatusNoContent {
		require.Empty(t, body)
		return
	}
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "application/json", media)
	require.NoError(t, json.Unmarshal(body, dest))
}

func newUser(t *testing.T) string {
	t.Helper()
	request := map[string]string{
		"email":      "qa-" + rand.Text() + "@example.com",
		"password":   rand.Text() + "Aa1!",
		"first_name": "Test",
	}
	resp := apiRunner.GetRunner().Create().Post("/auth/register").
		ContentType("application/json").JSON(request).Expect(t).End().Response
	var result struct {
		Token string `json:"token"`
	}
	check(t, resp, http.StatusCreated, &result)
	require.NotEmpty(t, result.Token)
	return result.Token
}

func createAds(t *testing.T, count int) []string {
	t.Helper()
	var photo bytes.Buffer
	require.NoError(t, png.Encode(&photo, image.NewGray(image.Rect(0, 0, 64, 64))))
	owner := newUser(t)
	result := make([]string, 0, count)
	for range count {
		ad := ads.CreateAdvertisement(t, owner, models.CreateRequest{
			Photos: []models.PhotoFile{{Name: "test.png", Data: photo.Bytes()}},
			Fields: map[string]string{
				"title":       "QA history " + rand.Text(),
				"description": "Временное объявление для проверки истории просмотров",
				"price":       "100", "quantity": "1",
			}})
		require.NotEmpty(t, ad.ID)
		t.Cleanup(func() { ads.DeleteAdvertisement(t, owner, ad.ID) })
		result = append(result, ad.ID)
	}
	return result
}

func ids(t *testing.T, resp *http.Response) []string {
	t.Helper()
	var result struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	check(t, resp, http.StatusOK, &result)
	require.NotNil(t, result.Items, "Ожидался массив items")
	values := make([]string, 0, len(result.Items))
	for _, item := range result.Items {
		require.NotEmpty(t, item.ID)
		values = append(values, item.ID)
	}
	return values
}

func TestRecentlyViewedLifecycle(t *testing.T) {
	setup(t)
	available := createAds(t, 1)
	token := newUser(t)
	require.Empty(t, ids(t, history.List(t, token)))
	check(t, history.Record(t, token, available[0]), http.StatusNoContent, nil)
	require.Equal(t, available[:1], ids(t, history.List(t, token)))
	check(t, history.Clear(t, token), http.StatusNoContent, nil)
	require.Empty(t, ids(t, history.List(t, token)))
}

func TestRecentlyViewedLimit(t *testing.T) {
	setup(t)
	available := createAds(t, 6)
	token := newUser(t)
	for i, id := range available[:6] {
		check(t, history.Record(t, token, id), http.StatusNoContent, nil)
		want := available[max(0, i-4) : i+1]
		require.ElementsMatch(t, want, ids(t, history.List(t, token)))
	}
}

func TestRecentlyViewedUnauthorized(t *testing.T) {
	setup(t)
	cases := map[string]func() *http.Response{
		"GET":    func() *http.Response { return history.List(t, "") },
		"POST":   func() *http.Response { return history.Record(t, "", "36bd3ffe-f031-4dfe-8cb1-c5a4bf0c590e") },
		"DELETE": func() *http.Response { return history.Clear(t, "") },
	}
	for method, send := range cases {
		t.Run(method, func(t *testing.T) {
			var result struct {
				Error   string `json:"error"`
				Message string `json:"message"`
			}
			check(t, send(), http.StatusUnauthorized, &result)
			require.NotEmpty(t, result.Error)
			require.NotEmpty(t, result.Message)
		})
	}
}
