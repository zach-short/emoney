package websocket

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func waitForRoomSize(t *testing.T, room string, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		Manager.mu.RLock()
		n := len(Manager.clients[room])
		Manager.mu.RUnlock()
		if n == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("room %q has %d clients, want %d", room, n, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestHandleWebSocketSuppressesPlayerLeftForAConnThatNeverJoined(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const room = "NOJOIN-GUARD"

	router := gin.New()
	router.GET("/ws/room/:code", HandleWebSocket)
	srv := httptest.NewServer(router)
	defer srv.Close()

	observerPairs := wsPairs(t, 1)
	observer := &Client{Conn: observerPairs[0].server, Room: room, PlayerID: "observer", PlayerName: "Observer"}
	Manager.AddClient(observer)
	t.Cleanup(func() { Manager.RemoveClient(observer) })
	waitForRoomSize(t, room, 1, 2*time.Second)

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/room/" + room
	dialHeader := http.Header{"Origin": {"http://localhost:3000"}}
	conn, _, err := websocket.DefaultDialer.Dial(url, dialHeader)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	waitForRoomSize(t, room, 2, 2*time.Second)

	conn.Close()

	waitForRoomSize(t, room, 1, 5*time.Second)

	select {
	case payload := <-observerPairs[0].got:
		t.Fatalf("observer received a broadcast for a conn that never joined: %s", payload)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestHandleWebSocketRepliesErrorForAnUnknownMessageType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const room = "UNKNOWN-TYPE"

	router := gin.New()
	router.GET("/ws/room/:code", HandleWebSocket)
	srv := httptest.NewServer(router)
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/room/" + room
	dialHeader := http.Header{"Origin": {"http://localhost:3000"}}
	conn, _, err := websocket.DefaultDialer.Dial(url, dialHeader)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	waitForRoomSize(t, room, 1, 2*time.Second)

	if err := conn.WriteJSON(Message{Type: "NOT_A_THING", Payload: map[string]interface{}{}}); err != nil {
		t.Fatalf("write: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var reply Message
	if err := conn.ReadJSON(&reply); err != nil {
		t.Fatalf("read reply: %v", err)
	}

	if reply.Type != "ERROR" {
		t.Fatalf("got message type %q, want ERROR", reply.Type)
	}
	text, ok := reply.Payload.(string)
	const want = "unknown message type: NOT_A_THING"
	if !ok || !strings.Contains(text, want) {
		t.Fatalf("got payload %v, want it to contain %q", reply.Payload, want)
	}
}
