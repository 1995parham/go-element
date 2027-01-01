package mcpserver

import (
	"testing"

	"github.com/1995parham/go-element/internal/infra/matrix"
)

func TestFilterRooms(t *testing.T) {
	t.Parallel()

	rooms := []matrix.Room{
		{ID: "!a:x", Name: "Garden Club", Unread: 3},
		{ID: "!b:x", Name: "Ada", DMWith: "@a.lovelace:x"},
	}

	if got := filterRooms(rooms, roomsArgs{Unread: true}); len(got) != 1 || got[0].ID != "!a:x" {
		t.Fatalf("unread filter: %+v", got)
	}
	if got := filterRooms(rooms, roomsArgs{Query: "lovelace"}); len(got) != 1 || got[0].ID != "!b:x" {
		t.Fatalf("query on DM user: %+v", got)
	}
	if got := filterRooms(rooms, roomsArgs{}); len(got) != 2 {
		t.Fatalf("no filter: %+v", got)
	}
}

// TestNewRegistersTools fails if any tool's input/output schema cannot be built,
// which the SDK reports by panicking at registration.
func TestNewRegistersTools(t *testing.T) {
	t.Parallel()

	if New(nil, nil, "test") == nil {
		t.Fatal("New returned nil")
	}
}
