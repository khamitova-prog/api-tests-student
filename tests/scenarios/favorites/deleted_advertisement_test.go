package favorites

import (
	"testing"

	base "api-tests-template/tests"
)

func TestFavoriteDisappearsAfterAdvertisementDeletion(t *testing.T) {
	base.SetupSuite()
	defer base.TearDownSuite()

	token, id, deleteAd := prepareFavorite(t)
	deleteAd()
	checkFavorite(t, token, id, false)
}
