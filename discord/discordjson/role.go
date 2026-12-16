package discordjson

import (
	jsoniter "github.com/json-iterator/go"
	"golang.org/x/xerrors"

	"github.com/tatsuworks/gateway/discord"
)

func (_ decoder) DecodeRole(buf []byte) (*discord.Role, error) {
	var (
		r   discord.Role
		err error
	)

	// Store only the inner role object; the event wraps it with guild_id.
	roleAny := jsoniter.Get(buf, "role")
	if roleAny.ValueType() != jsoniter.ObjectValue {
		return nil, xerrors.New("role event has no role object")
	}
	var role jsoniter.RawMessage
	roleAny.ToVal(&role)

	r.ID, err = snowflakeFromObject(role, "id")
	if err != nil {
		return nil, xerrors.Errorf("extract role id: %w", err)
	}

	r.GuildID, err = snowflakeFromObject(buf, "guild_id")
	if err != nil {
		return nil, xerrors.Errorf("extract guild id: %w", err)
	}

	r.Raw = role
	return &r, nil
}
func (_ decoder) DecodeRoleDelete(buf []byte) (*discord.RoleDelete, error) {
	var (
		r   discord.RoleDelete
		err error
	)

	r.ID, err = snowflakeFromObject(buf, "role_id")
	if err != nil {
		return nil, xerrors.Errorf("extract role id: %w", err)
	}

	r.GuildID, err = snowflakeFromObject(buf, "guild_id")
	if err != nil {
		return nil, xerrors.Errorf("extract guild id: %w", err)
	}

	return &r, nil
}
