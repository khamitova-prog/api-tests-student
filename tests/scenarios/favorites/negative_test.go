package favorites

import (
	"net/http"
	"os"
	"testing"

	advertisements "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/auth"
	favoritesManager "api-tests-template/internal/managers/favorites"
	base "api-tests-template/tests"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const missingFavoriteAdID = "00000000-0000-4000-8000-000000000000"

// checkFavoriteAPIError проверяет структуру ответа API с ошибкой.
func checkFavoriteAPIError(t *testing.T, body string) {
	t.Helper()

	require.True(t, gjson.Valid(body),
		"Ответ сервера должен содержать JSON")

	require.NotEmpty(t, gjson.Get(body, "error").String(),
		"Поле error не должно быть пустым")

	require.NotEmpty(t, gjson.Get(body, "message").String(),
		"Поле message не должно быть пустым")
}

func TestNonexistentAdvertisementInFavorites(t *testing.T) {
	base.SetupSuite()
	defer base.TearDownSuite()

	t.Log("Подготовка: авторизация пользователя")
	login := auth.Login(t, os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))

	cases := []struct {
		name    string
		call    func(*testing.T, string, string, int) string
		message string
	}{
		{"Добавление", favoritesManager.AddFavorite, "Advertisement not found"},
		{"Удаление", favoritesManager.DeleteFavorite, "Favorite not found"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("%s несуществующего объявления %s", tc.name, missingFavoriteAdID)
			body := tc.call(t, login.Token, missingFavoriteAdID, http.StatusNotFound)
			checkFavoriteAPIError(t, body)
			require.Equal(t, tc.message, gjson.Get(body, "message").String(),
				"%s: неверное сообщение HTTP 404, ответ %s", tc.name, body)
			t.Logf("HTTP 404 и сообщение проверены: %s", tc.message)
		})
	}
}

func TestAddOwnAdvertisementToFavorites(t *testing.T) {
	base.SetupSuite()
	defer base.TearDownSuite()

	t.Log("Подготовка: авторизация пользователя")

	login := auth.Login(
		t,
		os.Getenv("TEST_LOGIN"),
		os.Getenv("TEST_PASSWORD"),
	)

	t.Log("Шаг 1: создание собственного объявления")

	request := base.ValidCreateRequest(t)

	created := advertisements.CreateAdvertisement(
		t,
		login.Token,
		request,
	)

	require.NotEmpty(t, created.ID)

	// Удаляем созданное объявление после завершения теста.
	t.Cleanup(func() {
		t.Log("Очистка: удаление собственного объявления")

		advertisements.DeleteAdvertisement(
			t,
			login.Token,
			created.ID,
		)
	})

	t.Logf("Создано объявление ID=%s", created.ID)

	t.Log("Шаг 2: попытка добавить своё объявление в избранное")

	body := favoritesManager.AddFavorite(
		t,
		login.Token,
		created.ID,
		http.StatusForbidden,
	)

	checkFavoriteAPIError(t, body)

	t.Logf("Ответ API: %s", body)
	t.Log("Проверка 403 Forbidden пройдена")
}
