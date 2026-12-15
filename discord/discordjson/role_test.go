package discordjson

import (
	"testing"

	"cdr.dev/slog/sloggers/slogtest/assert"
)

func TestDecodeRoleStoresInnerRole(t *testing.T) {
	role := `{"id":"42","name":"Mods","permissions":"32","position":3}`
	buf := []byte(`{"guild_id":"7","role":` + role + `}`)

	r, err := (decoder{}).DecodeRole(buf)
	assert.Success(t, "decode role", err)
	assert.Equal(t, "role id", int64(42), r.ID)
	assert.Equal(t, "guild id", int64(7), r.GuildID)
	assert.Equal(t, "raw", role, string(r.Raw))
}

func TestDecodeRoleMissingRole(t *testing.T) {
	_, err := (decoder{}).DecodeRole([]byte(`{"guild_id":"7"}`))
	assert.Error(t, "decode role", err)
}
