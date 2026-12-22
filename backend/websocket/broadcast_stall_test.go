package websocket

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func stalledConn(t *testing.T) *websocket.Conn {
	t.Helper()

	var upgrader websocket.Upgrader
	served := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		served <- conn
	}))
	t.Cleanup(srv.Close)

	peer, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { peer.Close() })

	var server *websocket.Conn
	select {
	case server = <-served:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the upgrade")
	}
	t.Cleanup(func() { server.Close() })

	// Pin both socket buffers small so the fill stays quick. The send-side
	// pin holds (netstat showed Send-Q at exactly 16384 while a write was
	// blocked, 2026-09-17); the receive side autotuned up to ~526 KiB
	// regardless, which only means the fill writes ~540 KiB rather than 32.
	//
	// What the pin does not buy, on macOS: the stall is not permanent. About
	// five seconds after the window closes, a persist probe finds the peer's
	// grown receive buffer has room and the blocked write completes with no
	// error (measured 4.7s, same date). Every deadline these tests arm is
	// well under that, and each test asserts its deadline itself fired -
	// the timing and the timeout error - so the reopening cannot pass a test
	// for it. On Linux, where the backend runs, a peer that keeps answering
	// zero-window probes holds the write for as long as it likes: there is no
	// TCP timeout for a peer that is alive and not reading, only for one that
	// has stopped answering at all.
	if tcp, ok := server.UnderlyingConn().(*net.TCPConn); ok {
		tcp.SetWriteBuffer(16 << 10)
	}
	if tcp, ok := peer.UnderlyingConn().(*net.TCPConn); ok {
		tcp.SetReadBuffer(16 << 10)
	}

	// Fill the pipe. The peer never reads, so its receive buffer fills and
	// then this side's send buffer does; once a write makes no progress for
	// a while the socket is full. These are raw bytes on the underlying
	// net.Conn rather than websocket frames: the peer will never parse them,
	// and going around gorilla leaves its writer state untouched, so the conn
	// returned here carries no latched error and the next websocket write on
	// it is a real one that really blocks. A timed-out raw write is not fatal
	// to a net.Conn the way a timed-out frame is fatal to a websocket.Conn,
	// which is why the deadline set here can simply be cleared afterwards.
	//
	// Two passes. The bulk goes in 64 KiB chunks, but a large write refuses
	// to start once the free space is below the socket's low-water mark,
	// which leaves up to a couple of kilobytes free - enough for the small
	// frame the test is about to send to slip through and never block. Single
	// bytes take that space too, and only stop when there is none.
	raw := server.UnderlyingConn()
	filled := false
	for _, chunk := range [][]byte{make([]byte, 64<<10), {0}} {
		const attempts = 1 << 16
		filled = false
		for i := 0; i < attempts; i++ {
			raw.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))
			if _, err := raw.Write(chunk); err != nil {
				filled = true
				break
			}
		}
		if !filled {
			t.Fatalf("wrote %d chunks of %d bytes to a peer that never reads and the socket never filled", attempts, len(chunk))
		}
	}
	raw.SetWriteDeadline(time.Time{})
	return server
}

// shortWriteWait shortens the package deadline for one test and restores it
// afterwards. Safe because no test in this package calls t.Parallel, and every
// goroutine a test here starts is joined before the test returns.
func shortWriteWait(t *testing.T, d time.Duration) {
	t.Helper()
	was := writeWait
	writeWait = d
	t.Cleanup(func() { writeWait = was })
}

func returnsWithin(t *testing.T, limit time.Duration, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("%s did not return within %v", what, limit)
	}
}

func waitUntilWriting(t *testing.T, client *Client) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for client.writeMu.TryLock() {
		client.writeMu.Unlock()
		if time.Now().After(deadline) {
			t.Fatal("no goroutine ever started writing to the client")
		}
		time.Sleep(time.Millisecond)
	}
}

// isTimeout reports whether err is a write that hit its deadline. gorilla
// wraps a timed-out write in its own net.Error (conn.go, hideTempErr), which
// keeps Timeout() but does not unwrap to os.ErrDeadlineExceeded, so errors.Is
// would be the wrong test.
func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func TestWriteJSONGivesUpOnAStalledPeerWhenTheDeadlinePasses(t *testing.T) {
	shortWriteWait(t, 500*time.Millisecond)
	client := &Client{Conn: stalledConn(t), Room: "STALL", PlayerID: "stalled", PlayerName: "Stalled"}

	var err error
	started := time.Now()
	returnsWithin(t, writeWait+3*time.Second, "WriteJSON to a stalled peer", func() {
		err = client.WriteJSON(Message{
			Type:    "TRANSFER",
			Payload: map[string]interface{}{"notification": "stuck"},
		})
	})
	took := time.Since(started)

	if !isTimeout(err) {
		t.Fatalf("WriteJSON returned %v after %v, want a timeout", err, took)
	}
	if took < writeWait-writeWait/10 {
		t.Fatalf("WriteJSON gave up after %v, before the %v deadline", took, writeWait)
	}

	started = time.Now()
	if err := client.WriteJSON(Message{Type: "PING"}); err == nil {
		t.Fatal("a write after a timeout succeeded; gorilla should have latched the error")
	}
	if since := time.Since(started); since > writeWait/2 {
		t.Fatalf("a write after a timeout took %v; it should fail at once, not wait another deadline", since)
	}
}

func TestBroadcastPrunesAStalledPeerAndDeliversToTheRest(t *testing.T) {
	shortWriteWait(t, 500*time.Millisecond)
	const room = "STALL"

	rm := NewRoomManager()
	stalled := &Client{Conn: stalledConn(t), Room: room, PlayerID: "stalled", PlayerName: "Stalled"}
	live := wsPairs(t, 1)[0]
	liveClient := &Client{Conn: live.server, Room: room, PlayerID: "live", PlayerName: "Live"}
	rm.AddClient(stalled)
	rm.AddClient(liveClient)

	returnsWithin(t, writeWait+3*time.Second, "Broadcast to a room with a stalled peer", func() {
		rm.Broadcast(room, Message{
			Type:    "TRANSFER",
			Payload: map[string]interface{}{"notification": "delivered"},
		})
	})

	select {
	case payload := <-live.got:
		if !strings.Contains(string(payload), "delivered") {
			t.Fatalf("live client got %q, want the broadcast notification", payload)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("live client never received the broadcast")
	}

	rm.mu.RLock()
	stalledKept := rm.clients[room][stalled]
	liveKept := rm.clients[room][liveClient]
	rm.mu.RUnlock()
	if stalledKept {
		t.Error("Broadcast left the stalled client in the room")
	}
	if !liveKept {
		t.Error("Broadcast pruned the live client")
	}
	wantConnClosed(t, stalled, "the stalled peer")
}

func TestBroadcastToAStalledPeerDoesNotHoldTheHubLock(t *testing.T) {
	shortWriteWait(t, 2*time.Second)
	const promptly = 500 * time.Millisecond

	rm := NewRoomManager()
	stalled := &Client{Conn: stalledConn(t), Room: "STUCK", PlayerID: "stalled", PlayerName: "Stalled"}
	rm.AddClient(stalled)

	pairs := wsPairs(t, 2)
	elsewhere := &Client{Conn: pairs[0].server, Room: "ELSEWHERE", PlayerID: "elsewhere", PlayerName: "Elsewhere"}
	joiner := &Client{Conn: pairs[1].server, Room: "ELSEWHERE", PlayerID: "joiner", PlayerName: "Joiner"}
	rm.AddClient(elsewhere)

	stuck := make(chan struct{})
	go func() {
		defer close(stuck)
		rm.Broadcast("STUCK", Message{
			Type:    "TRANSFER",
			Payload: map[string]interface{}{"notification": "stuck"},
		})
	}()
	waitUntilWriting(t, stalled)

	returnsWithin(t, promptly, "AddClient while a broadcast elsewhere is stalled", func() {
		rm.AddClient(joiner)
	})
	returnsWithin(t, promptly, "Broadcast to another room while a broadcast elsewhere is stalled", func() {
		rm.Broadcast("ELSEWHERE", Message{
			Type:    "TRANSFER",
			Payload: map[string]interface{}{"notification": "unaffected"},
		})
	})
	for i, pair := range pairs {
		select {
		case payload := <-pair.got:
			if !strings.Contains(string(payload), "unaffected") {
				t.Fatalf("client %d in the other room got %q, want the broadcast", i, payload)
			}
		case <-time.After(promptly):
			t.Fatalf("client %d in the other room never received the broadcast", i)
		}
	}
	returnsWithin(t, promptly, "RemoveClient while a broadcast elsewhere is stalled", func() {
		rm.RemoveClient(joiner)
	})

	select {
	case <-stuck:
	case <-time.After(writeWait + time.Second):
		t.Fatal("the broadcast to the stalled peer did not return when the deadline passed")
	}
}

func TestAPanicInsideTheFanOutDoesNotLeakTheHubLock(t *testing.T) {
	const room = "PANIC"
	rm := NewRoomManager()
	rm.AddClient(&Client{Conn: nil, Room: room, PlayerID: "broken", PlayerName: "Broken"})

	var recovered interface{}
	func() {
		defer func() { recovered = recover() }()
		rm.Broadcast(room, Message{
			Type:    "TRANSFER",
			Payload: map[string]interface{}{"notification": "boom"},
		})
	}()
	if recovered == nil {
		t.Fatal("Broadcast to a client with no conn did not panic, so nothing was injected into the fan-out")
	}

	pair := wsPairs(t, 1)[0]
	after := &Client{Conn: pair.server, Room: "AFTER", PlayerID: "after", PlayerName: "After"}
	returnsWithin(t, 500*time.Millisecond, "AddClient after a panic inside Broadcast", func() {
		rm.AddClient(after)
	})
	returnsWithin(t, 500*time.Millisecond, "Broadcast after a panic inside Broadcast", func() {
		rm.Broadcast("AFTER", Message{
			Type:    "TRANSFER",
			Payload: map[string]interface{}{"notification": "still running"},
		})
	})
	select {
	case payload := <-pair.got:
		if !strings.Contains(string(payload), "still running") {
			t.Fatalf("client got %q, want the broadcast", payload)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("the client never received the broadcast after the panic")
	}
}

func TestWriteWaitIsTheValueBoardRowElevenChose(t *testing.T) {
	if writeWait != 10*time.Second {
		t.Fatalf("writeWait is %v, not the 10s board row 11 chose; the reasoning is on writeWait's doc comment in types.go and in the ledger step the row's DONE cell names - change it there first", writeWait)
	}
}
