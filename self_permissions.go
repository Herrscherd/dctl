package dctl

import (
	"context"
	"fmt"
	"slices"
	"strconv"
)

const allPerms = ^Perm(0)

// Permissions returns the server-wide permissions the bot holds on guildID,
// computed from the @everyone role and the bot's roles. An administrator holds
// every permission. Channel overwrites are not applied. The server is resolved
// as in [Members.Get].
func (s *Self) Permissions(ctx context.Context, guildID string) (Perm, error) {
	gid, err := s.def.resolveGuild(ctx, guildID)
	if err != nil {
		return 0, err
	}
	botID, err := s.def.appIDOnce(ctx)
	if err != nil {
		return 0, err
	}
	member, err := (&Members{rt: s.rt, def: s.def}).Get(ctx, gid, botID)
	if err != nil {
		return 0, err
	}
	roles, err := (&Roles{rt: s.rt, def: s.def}).List(ctx, gid)
	if err != nil {
		return 0, err
	}
	return guildPermissions(gid, member.Roles, roles)
}

func guildPermissions(guildID string, memberRoles []string, roles []Role) (Perm, error) {
	var granted Perm
	for _, role := range roles {
		if role.ID != guildID && !slices.Contains(memberRoles, role.ID) {
			continue
		}
		bits, err := strconv.ParseUint(role.Permissions, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("dctl: permissions of role %s: %w", role.ID, err)
		}
		granted |= Perm(bits)
	}
	if granted.Has(PermAdministrator) {
		return allPerms, nil
	}
	return granted, nil
}
