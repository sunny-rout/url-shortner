package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/sunny-rout/url-shortner/go/utils"
)

func TestGenerateShortCode(t *testing.T) {
	t.Run("returns 6 character code", func(t *testing.T) {
		code := utils.GenerateShortCode("https://google.com")
		assert.Len(t, code, 6)
	})

	t.Run("same url produces same code", func(t *testing.T) {
		code1 := utils.GenerateShortCode("https://google.com")
		code2 := utils.GenerateShortCode("https://google.com")
		assert.Equal(t, code1, code2)
	})

	t.Run("different urls produce different codes", func(t *testing.T) {
		code1 := utils.GenerateShortCode("https://google.com")
		code2 := utils.GenerateShortCode("https://github.com")
		assert.NotEqual(t, code1, code2)
	})

	t.Run("code contains only base62 characters", func(t *testing.T) {
		code := utils.GenerateShortCode("https://google.com")
		for _, c := range code {
			isLower := c >= 'a' && c <= 'z'
			isUpper := c >= 'A' && c <= 'Z'
			isDigit := c >= '0' && c <= '9'
			assert.True(t, isLower || isUpper || isDigit,
				"character %c is not base62", c)
		}
	})

	t.Run("handles empty string without panic", func(t *testing.T) {
		assert.NotPanics(t, func() {
			code := utils.GenerateShortCode("")
			assert.Len(t, code, 6)
		})
	})
}
