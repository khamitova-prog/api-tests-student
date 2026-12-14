package favorites

import (
	"net/http"
	"os"
	"testing"

	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/auth"
	favoritesManager "api-tests-template/internal/managers/favorites"
	base "api-tests-template/tests"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// checkFavorite проверяет наличие или отсутствие объявления по ID в избранном покупателя.
func checkFavorite(t *testing.T, token, id string, want bool) {
	t.Helper()

	body := favoritesManager.GetFavorites(t, token, http.StatusOK)
	require.True(t, gjson.Valid(body), "Некорректный JSON избранного: %s", body)
	items := gjson.Get(body, "items")
	require.True(t, items.IsArray(), "Ожидался массив items: %s", body)

	found := false
	for _, item := range items.Array() {
		adID := item.Get("advertisement.id").String()
		require.NotEmpty(t, adID, "В избранном отсутствует advertisement.id: %s", item.Raw)
		if adID == id {
			found = true
			break
		}
	}
	require.Equal(t, want, found, "GET /favorites: наличие объявления %s, ответ %s", id, body)
	t.Logf("GET /favorites: объявление %s найдено: %t", id, found)
}

// prepareFavorite создаёт объявление владельца и добавляет его в избранное покупателя.
func prepareFavorite(t *testing.T) (buyerToken, adID string, deleteAd func()) {
	t.Helper()

	t.Log("Подготовка: вход владельца и покупателя")
	owner := auth.Login(t, os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
	buyer := auth.Login(t, os.Getenv("TEST_BUYER_LOGIN"), os.Getenv("TEST_BUYER_PASSWORD"))
	require.NotEqual(t, owner.User.Id, buyer.User.Id, "Для избранного нужны два разных аккаунта")

	ad := advertisements.CreateAdvertisement(t, owner.Token, base.ValidCreateRequest(t))
	require.NotEmpty(t, ad.ID, "Сервер не вернул ID объявления")
	deleted := false
	deleteAd = func() {
		if !deleted {
			t.Logf("Владелец удаляет объявление %s", ad.ID)
			advertisements.DeleteAdvertisement(t, owner.Token, ad.ID)
			deleted = true
		}
	}
	t.Cleanup(deleteAd)

	t.Logf("Покупатель добавляет объявление %s в избранное", ad.ID)
	favoritesManager.AddFavorite(t, buyer.Token, ad.ID, http.StatusCreated)
	checkFavorite(t, buyer.Token, ad.ID, true)
	return buyer.Token, ad.ID, deleteAd
}

func TestAddAndRemoveFavorite(t *testing.T) {
	base.SetupSuite()
	defer base.TearDownSuite()

	token, id, _ := prepareFavorite(t)
	t.Logf("Покупатель удаляет объявление %s из избранного", id)
	favoritesManager.DeleteFavorite(t, token, id, http.StatusNoContent)
	checkFavorite(t, token, id, false)
}
