package websocket

import (
	"sync"
	"testing"
)

func kickRoom(t *testing.T, rm *RoomManager, room string, ids ...string) []*Client {
	t.Helper()

	pairs := wsPairs(t, len(ids))
	clients := make([]*Client, len(ids))
	for i, id := range ids {
		clients[i] = &Client{Conn: pairs[i].server, Room: room, PlayerID: id, PlayerName: id}
		rm.AddClient(clients[i])
	}
	return clients
}

func wantConnClosed(t *testing.T, client *Client, who string) {
	t.Helper()
	if err := client.WriteJSON(Message{Type: "PING"}); err == nil {
		t.Fatalf("%s's conn still accepts writes, so it was never closed", who)
	}
}

func wantConnOpen(t *testing.T, client *Client, who string) {
	t.Helper()
	if err := client.WriteJSON(Message{Type: "PING"}); err != nil {
		t.Fatalf("%s's conn was closed and should not have been: %v", who, err)
	}
}

func TestCloseClientByPlayerIDClosesOnlyTheTarget(t *testing.T) {
	const room = "KICK"

	rm := NewRoomManager()
	clients := kickRoom(t, rm, room, "alice", "bob", "carol")

	if closed := rm.CloseClientByPlayerID(room, "bob"); closed != 1 {
		t.Fatalf("CloseClientByPlayerID closed %d conns, want 1", closed)
	}

	wantConnClosed(t, clients[1], "bob")
	wantConnOpen(t, clients[0], "alice")
	wantConnOpen(t, clients[2], "carol")
}

func TestCloseClientByPlayerIDLeavesTheRoomMapToTheOwningGoroutine(t *testing.T) {
	const room = "KICK"

	rm := NewRoomManager()
	kickRoom(t, rm, room, "alice", "bob", "carol")

	rm.CloseClientByPlayerID(room, "bob")

	rm.mu.RLock()
	remaining := len(rm.clients[room])
	rm.mu.RUnlock()

	if remaining != 3 {
		t.Fatalf("room %q has %d clients after the close, want all 3 left for RemoveClient", room, remaining)
	}
}

func TestCloseClientByPlayerIDIgnoresAPlayerWhoIsNotConnected(t *testing.T) {
	const room = "KICK"

	rm := NewRoomManager()
	clients := kickRoom(t, rm, room, "alice", "bob")

	if closed := rm.CloseClientByPlayerID(room, "nobody"); closed != 0 {
		t.Fatalf("CloseClientByPlayerID closed %d conns for an absent player, want 0", closed)
	}

	wantConnOpen(t, clients[0], "alice")
	wantConnOpen(t, clients[1], "bob")
}

func TestCloseClientByPlayerIDIgnoresAnUnknownRoom(t *testing.T) {
	rm := NewRoomManager()
	clients := kickRoom(t, rm, "KICK", "alice")

	if closed := rm.CloseClientByPlayerID("SOMEWHERE-ELSE", "alice"); closed != 0 {
		t.Fatalf("CloseClientByPlayerID closed %d conns in a room with no clients, want 0", closed)
	}

	wantConnOpen(t, clients[0], "alice")
}

func TestCloseClientByPlayerIDDoesNotCloseTheSamePlayerInAnotherRoom(t *testing.T) {
	rm := NewRoomManager()
	here := kickRoom(t, rm, "HERE", "alice")
	elsewhere := kickRoom(t, rm, "THERE", "alice")

	if closed := rm.CloseClientByPlayerID("HERE", "alice"); closed != 1 {
		t.Fatalf("CloseClientByPlayerID closed %d conns, want 1", closed)
	}

	wantConnClosed(t, here[0], "alice in HERE")
	wantConnOpen(t, elsewhere[0], "alice in THERE")
}

func TestCloseClientByPlayerIDRefusesTheEmptyPlayerID(t *testing.T) {
	const room = "KICK"

	rm := NewRoomManager()
	clients := kickRoom(t, rm, room, "", "", "alice")

	if closed := rm.CloseClientByPlayerID(room, ""); closed != 0 {
		t.Fatalf("CloseClientByPlayerID closed %d unseated conns, want 0", closed)
	}

	wantConnOpen(t, clients[0], "an unseated conn")
	wantConnOpen(t, clients[1], "a second unseated conn")
	wantConnOpen(t, clients[2], "alice")
}

func TestCloseClientByPlayerIDClosesEverySessionOnePlayerHasOpen(t *testing.T) {
	const room = "KICK"

	rm := NewRoomManager()
	clients := kickRoom(t, rm, room, "bob", "bob", "alice")

	if closed := rm.CloseClientByPlayerID(room, "bob"); closed != 2 {
		t.Fatalf("CloseClientByPlayerID closed %d of bob's 2 conns, want 2", closed)
	}

	wantConnClosed(t, clients[0], "bob's first session")
	wantConnClosed(t, clients[1], "bob's second session")
	wantConnOpen(t, clients[2], "alice")
}

func TestCloseClientByPlayerIDIsSafeAgainstSeatingBroadcastsAndRoomChurn(t *testing.T) {
	const (
		room       = "RACE"
		clientN    = 6
		closerN    = 3
		iterations = 300
	)

	rm := NewRoomManager()
	ids := make([]string, clientN)
	for i := range ids {
		ids[i] = "player"
	}
	clients := kickRoom(t, rm, room, ids...)

	for i, client := range clients {
		killConn(t, client.Conn, i)
	}

	var wg sync.WaitGroup

	for i := range clients {
		client := clients[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < iterations; n++ {
				rm.SeatClient(client, "player", "Player")
			}
		}()
	}

	for i := 0; i < closerN; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < iterations; n++ {
				rm.CloseClientByPlayerID(room, "player")
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := 0; n < iterations; n++ {
			rm.RemoveClient(clients[0])
			rm.AddClient(clients[0])
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := 0; n < iterations; n++ {
			rm.Broadcast(room, Message{
				Type:    "PLAYER_KICKED",
				Payload: map[string]interface{}{"notification": "race"},
			})
		}
	}()

	wg.Wait()
}
