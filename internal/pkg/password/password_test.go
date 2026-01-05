package password

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHash(t *testing.T) {
	t.Run("hashes password successfully", func(t *testing.T) {
		pwd := "mySecurePassword123"
		hash, err := Hash(pwd)

		require.NoError(t, err)
		assert.NotEmpty(t, hash)
		assert.NotEqual(t, pwd, hash)
	})

	t.Run("generates different hashes for same password", func(t *testing.T) {
		pwd := "mySecurePassword123"
		hash1, _ := Hash(pwd)
		hash2, _ := Hash(pwd)

		assert.NotEqual(t, hash1, hash2)
	})
}

func TestVerify(t *testing.T) {
	t.Run("verifies correct password", func(t *testing.T) {
		pwd := "mySecurePassword123"
		hash, _ := Hash(pwd)

		assert.True(t, Verify(pwd, hash))
	})

	t.Run("rejects incorrect password", func(t *testing.T) {
		pwd := "mySecurePassword123"
		wrongPwd := "wrongPassword"
		hash, _ := Hash(pwd)

		assert.False(t, Verify(wrongPwd, hash))
	})

	t.Run("rejects invalid hash", func(t *testing.T) {
		assert.False(t, Verify("password", "invalid-hash"))
	})
}
