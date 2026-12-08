package recentlyViewed

import (
	"net/http"
	"testing"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

const endpoint = "/recently-viewed"

func List(t *testing.T, token string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Get(endpoint).Expect(t).End().Response
}

func Record(t *testing.T, token, id string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Post(endpoint).
		ContentType("application/json").JSON(map[string]string{"advertisement_id": id}).Expect(t).End().Response
}

func Clear(t *testing.T, token string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Delete(endpoint).Expect(t).End().Response
}
