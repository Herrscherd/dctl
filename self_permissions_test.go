package dctl

import (
	"context"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func TestSelfPermissionsCombinesEveryoneAndBotRoles(t *testing.T) {
	s := transport.NewStub().
		Reply(`{"id":"b1"}`).
		Reply(`{"roles":["r1"]}`).
		Reply(`[{"id":"g1","permissions":"2"},{"id":"r1","permissions":"16"},{"id":"r2","permissions":"4"}]`)
	got, err := self(s).Permissions(context.Background(), "g1")
	if err != nil {
		t.Fatal(err)
	}
	if want := PermKickMembers | PermManageChannels; got != want {
		t.Errorf("perms = %d, want %d (everyone + r1, not the unassigned r2)", got, want)
	}
	if c := s.Calls()[1]; c.Path != "/guilds/g1/members/b1" {
		t.Errorf("member path = %s", c.Path)
	}
}

func TestSelfPermissionsAdministratorHoldsEverything(t *testing.T) {
	s := transport.NewStub().
		Reply(`{"id":"b1"}`).
		Reply(`{"roles":["r1"]}`).
		Reply(`[{"id":"g1","permissions":"0"},{"id":"r1","permissions":"8"}]`)
	got, err := self(s).Permissions(context.Background(), "g1")
	if err != nil {
		t.Fatal(err)
	}
	if got != allPerms {
		t.Errorf("perms = %d, want every bit", got)
	}
}

func TestSelfPermissionsRejectsMalformedRole(t *testing.T) {
	s := transport.NewStub().
		Reply(`{"id":"b1"}`).
		Reply(`{"roles":[]}`).
		Reply(`[{"id":"g1","permissions":"x"}]`)
	if _, err := self(s).Permissions(context.Background(), "g1"); err == nil {
		t.Fatal("want an error for a role whose permissions are not a number")
	}
}
