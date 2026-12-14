package tests

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/utils"

	"github.com/stretchr/testify/require"
)

const (
	testDescription = "Тестовое объявление для проверки API создания"
	testPrice       = "4999"
	testQuantity    = "2"
)

// makeTestPhoto создаёт корректное PNG-изображение в памяти.
func makeTestPhoto(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 64, 64))

	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(x * 4),
				G: uint8(y * 4),
				B: 120,
				A: 255,
			})
		}
	}

	var buffer bytes.Buffer
	require.NoError(t, png.Encode(&buffer, img))

	return buffer.Bytes()
}

// ValidCreateRequest собирает форму объявления с уникальным названием и PNG.
func ValidCreateRequest(t *testing.T) models.CreateRequest {
	t.Helper()

	return models.CreateRequest{
		Fields: map[string]string{
			"title":       "QA Test " + utils.RandomString(12),
			"description": testDescription,
			"price":       testPrice,
			"quantity":    testQuantity,
		},
		Photos: []models.PhotoFile{
			{
				Name: "photo.png",
				Data: makeTestPhoto(t),
			},
		},
	}
}

