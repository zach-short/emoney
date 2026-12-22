package websocket

import (
	"bytes"
	"log"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/zachmshort/emoney-backend/models"
)

func testClient() *Client {
	return &Client{Room: "ABCD", PlayerID: "507f1f77bcf86cd799439012", PlayerName: "Tester"}
}

func validManagePayload() map[string]any {
	return map[string]any{
		"amount":         "100",
		"roomId":         "507f1f77bcf86cd799439011",
		"playerId":       "507f1f77bcf86cd799439012",
		"properties":     []any{},
		"managementType": "HOUSES",
	}
}

func validTransferPayload() map[string]any {
	return map[string]any{
		"amount":       "100",
		"roomId":       "507f1f77bcf86cd799439011",
		"reason":       "rent",
		"transferType": "SEND",
	}
}

func validBankPayload() map[string]any {
	return map[string]any{
		"amount":          "100",
		"roomId":          "507f1f77bcf86cd799439011",
		"toPlayerId":      "507f1f77bcf86cd799439012",
		"transactionType": "BANKER_ADD",
	}
}

func validFreeParkingPayload() map[string]any {
	return map[string]any{
		"amount":          "100",
		"roomId":          "507f1f77bcf86cd799439011",
		"playerId":        "507f1f77bcf86cd799439012",
		"freeParkingType": "ADD",
	}
}

func validPurchasePayload() map[string]any {
	return map[string]any{
		"price":      float64(60),
		"buyerId":    "507f1f77bcf86cd799439012",
		"propertyId": "507f1f77bcf86cd799439013",
	}
}

func manageErr(t *testing.T, payload any) error {
	t.Helper()
	return NewRoomManager().handleManageProperties(testClient(), Message{
		Type:    "MANAGE_PROPERTIES",
		Payload: payload,
	})
}

func transferErr(t *testing.T, payload any) error {
	t.Helper()
	return NewRoomManager().handleTransfer(testClient(), Message{
		Type:    "TRANSFER",
		Payload: payload,
	})
}

func purchaseErr(t *testing.T, payload any) error {
	t.Helper()
	return NewRoomManager().handlePropertyPurchase(testClient(), Message{
		Type:    "PURCHASE_PROPERTY",
		Payload: payload,
	})
}

func wantErrEqual(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", want)
	}
	if err.Error() != want {
		t.Fatalf("expected error %q, got %q", want, err.Error())
	}
}

func wantErrContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error containing %q, got nil", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("expected an error containing %q, got %q", want, err.Error())
	}
}

func TestManagePropertiesRejectsUnrecognizedManagementType(t *testing.T) {
	payload := validManagePayload()
	payload["managementType"] = "HOUSE"

	err := manageErr(t, payload)

	wantErrEqual(t, err, "invalid management type: HOUSE")
}

func TestManagePropertiesRejectsUntrimmedManagementType(t *testing.T) {
	payload := validManagePayload()
	payload["managementType"] = " MORTGAGE"

	err := manageErr(t, payload)

	wantErrEqual(t, err, "invalid management type:  MORTGAGE")
}

func TestManagePropertiesRejectsNonObjectPayload(t *testing.T) {
	err := manageErr(t, "not-an-object")

	wantErrEqual(t, err, "invalid payload format")
}

func TestManagePropertiesRejectsMissingAmount(t *testing.T) {
	payload := validManagePayload()
	delete(payload, "amount")

	err := manageErr(t, payload)

	wantErrEqual(t, err, "missing amount field")
}

func TestManagePropertiesRejectsUnparseableStringAmount(t *testing.T) {
	payload := validManagePayload()
	payload["amount"] = "one hundred"

	err := manageErr(t, payload)

	wantErrContains(t, err, "invalid amount value")
}

func TestManagePropertiesRejectsAmountOfUnsupportedType(t *testing.T) {
	payload := validManagePayload()
	payload["amount"] = true

	err := manageErr(t, payload)

	wantErrEqual(t, err, "unexpected type for amount: bool")
}

func TestManagePropertiesAcceptsFloatAmountFromJSON(t *testing.T) {
	payload := validManagePayload()
	payload["amount"] = float64(100)
	payload["managementType"] = "HOUSE"

	err := manageErr(t, payload)

	wantErrEqual(t, err, "invalid management type: HOUSE")
}

func TestManagePropertiesRejectsMalformedRoomID(t *testing.T) {
	payload := validManagePayload()
	payload["roomId"] = "not-an-object-id"

	err := manageErr(t, payload)

	wantErrContains(t, err, "invalid room ID")
}

func TestManagePropertiesRejectsMalformedPlayerID(t *testing.T) {
	payload := validManagePayload()
	payload["playerId"] = "not-an-object-id"

	err := manageErr(t, payload)

	wantErrContains(t, err, "invalid player ID")
}

func TestManagePropertiesRejectsNonArrayProperties(t *testing.T) {
	payload := validManagePayload()
	payload["properties"] = "not-an-array"

	err := manageErr(t, payload)

	wantErrContains(t, err, "invalid properties")
}

func TestTransferRejectsUnrecognizedTransferType(t *testing.T) {
	payload := validTransferPayload()
	payload["transferType"] = "SENT"

	err := transferErr(t, payload)

	wantErrEqual(t, err, "invalid transfer type: SENT")
}

func TestTransferRejectsRequestTypeAsUnimplemented(t *testing.T) {
	payload := validTransferPayload()
	payload["transferType"] = "REQUEST"

	err := transferErr(t, payload)

	wantErrEqual(t, err, "request transfers not implemented yet")
}

func TestTransferRejectsNonObjectPayload(t *testing.T) {
	err := transferErr(t, "not-an-object")

	wantErrEqual(t, err, "invalid payload format")
}

func TestTransferRejectsUnparseableAmount(t *testing.T) {
	payload := validTransferPayload()
	payload["amount"] = "one hundred"
	payload["transferType"] = "SENT"

	err := transferErr(t, payload)

	wantErrContains(t, err, "invalid amount")
}

func TestTransferRejectsMalformedRoomID(t *testing.T) {
	payload := validTransferPayload()
	payload["roomId"] = "not-an-object-id"
	payload["transferType"] = "SENT"

	err := transferErr(t, payload)

	wantErrContains(t, err, "invalid room ID")
}

func TestTransferRejectsMalformedFromPlayerID(t *testing.T) {
	payload := validTransferPayload()
	payload["fromPlayerId"] = "not-an-object-id"
	payload["toPlayerId"] = "507f1f77bcf86cd799439012"

	err := transferErr(t, payload)

	wantErrContains(t, err, "invalid fromPlayerId")
}

func TestTransferRejectsMalformedToPlayerID(t *testing.T) {
	payload := validTransferPayload()
	payload["fromPlayerId"] = "507f1f77bcf86cd799439012"
	payload["toPlayerId"] = "not-an-object-id"

	err := transferErr(t, payload)

	wantErrContains(t, err, "invalid toPlayerId")
}

func transferOutcome(t *testing.T, payload any) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = NewRoomManager().handleTransfer(testClient(), Message{
		Type:    "TRANSFER",
		Payload: payload,
	})
	return err, false
}

func TestTransferRejectsNegativeSend(t *testing.T) {
	payload := validTransferPayload()
	payload["amount"] = "-100"
	payload["fromPlayerId"] = "507f1f77bcf86cd799439012"
	payload["toPlayerId"] = "507f1f77bcf86cd799439013"

	err, panicked := transferOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a transfer has to be at least $1")
}

func TestTransferRejectsZeroAmount(t *testing.T) {
	payload := validTransferPayload()
	payload["amount"] = "0"
	payload["fromPlayerId"] = "507f1f77bcf86cd799439012"
	payload["toPlayerId"] = "507f1f77bcf86cd799439013"

	err, panicked := transferOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a transfer has to be at least $1")
}

func TestTransferChecksTheAmountBeforeTheTransferType(t *testing.T) {
	payload := validTransferPayload()
	payload["amount"] = "-100"
	payload["transferType"] = "SENT"

	err, _ := transferOutcome(t, payload)

	wantErrEqual(t, err, "a transfer has to be at least $1")
}

func bankTransactionOutcome(t *testing.T, payload any) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = NewRoomManager().handleBankTransaction(testClient(), Message{
		Type:    "BANKER_TRANSACTION",
		Payload: payload,
	})
	return err, false
}

func TestBankTransactionRejectsUnrecognizedTransactionType(t *testing.T) {
	payload := validBankPayload()
	payload["transactionType"] = "BANKER_REMOVED"

	err, panicked := bankTransactionOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid transaction type: BANKER_REMOVED")
}

func TestBankTransactionRejectsEmptyTransactionType(t *testing.T) {
	payload := validBankPayload()
	payload["transactionType"] = ""

	err, panicked := bankTransactionOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid transaction type: ")
}

func TestBankTransactionRejectsBeforeReadingThePlayer(t *testing.T) {
	payload := validBankPayload()
	payload["transactionType"] = "NOPE"

	_, panicked := bankTransactionOutcome(t, payload)

	if panicked {
		t.Fatal("handleBankTransaction reached the database before validating transactionType")
	}
}

func TestBankTransactionAcceptsBankerAdd(t *testing.T) {
	payload := validBankPayload()
	payload["transactionType"] = "BANKER_ADD"

	err, panicked := bankTransactionOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected BANKER_ADD to be accepted and reach the database, got %v", err)
	}
}

func TestBankTransactionAcceptsBankerRemove(t *testing.T) {
	payload := validBankPayload()
	payload["transactionType"] = "BANKER_REMOVE"

	err, panicked := bankTransactionOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected BANKER_REMOVE to be accepted and reach the database, got %v", err)
	}
}

func TestBankTransactionRejectsNonObjectPayload(t *testing.T) {
	err, _ := bankTransactionOutcome(t, "not-an-object")

	wantErrEqual(t, err, "invalid payload format")
}

func TestBankTransactionRejectsUnparseableAmount(t *testing.T) {
	payload := validBankPayload()
	payload["amount"] = "one hundred"

	err, _ := bankTransactionOutcome(t, payload)

	wantErrContains(t, err, "invalid amount")
}

func TestBankTransactionRejectsMalformedTargetPlayerID(t *testing.T) {
	payload := validBankPayload()
	payload["toPlayerId"] = "not-an-object-id"

	err, _ := bankTransactionOutcome(t, payload)

	wantErrContains(t, err, "invalid target player ID")
}

func TestBankTransactionReportsMalformedRoomIDAsATargetPlayerError(t *testing.T) {
	payload := validBankPayload()
	payload["roomId"] = "not-an-object-id"

	err, _ := bankTransactionOutcome(t, payload)

	wantErrContains(t, err, "invalid target player ID")
}

func TestBankTransactionRejectsNegativeAmount(t *testing.T) {
	payload := validBankPayload()
	payload["amount"] = "-100"

	err, panicked := bankTransactionOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a bank transaction has to be at least $1")
}

func TestBankTransactionRejectsZeroAmount(t *testing.T) {
	payload := validBankPayload()
	payload["amount"] = "0"

	err, panicked := bankTransactionOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a bank transaction has to be at least $1")
}

func TestBankTransactionChecksTheAmountBeforeTheTransactionType(t *testing.T) {
	payload := validBankPayload()
	payload["amount"] = "-100"
	payload["transactionType"] = "BANKER_ADDED"

	err, _ := bankTransactionOutcome(t, payload)

	wantErrEqual(t, err, "a bank transaction has to be at least $1")
}

func freeParkingOutcome(t *testing.T, payload any) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = NewRoomManager().freeParking(testClient(), Message{
		Type:    "FREE_PARKING",
		Payload: payload,
	})
	return err, false
}

func TestFreeParkingRejectsUnrecognizedType(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["freeParkingType"] = "COLLECT"

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid free parking type: COLLECT")
}

func TestFreeParkingRejectsEmptyType(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["freeParkingType"] = ""

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid free parking type: ")
}

func TestFreeParkingRejectsLowercaseType(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["freeParkingType"] = "add"

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid free parking type: add")
}

func TestFreeParkingRejectsBeforeReadingThePlayer(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["freeParkingType"] = "NOPE"

	_, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("freeParking reached the database before validating freeParkingType")
	}
}

func TestFreeParkingAcceptsAdd(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["freeParkingType"] = "ADD"

	err, panicked := freeParkingOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected ADD to be accepted and reach the database, got %v", err)
	}
}

func TestFreeParkingAcceptsRemove(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["freeParkingType"] = "REMOVE"

	err, panicked := freeParkingOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected REMOVE to be accepted and reach the database, got %v", err)
	}
}

func TestFreeParkingRejectsNonObjectPayload(t *testing.T) {
	err, _ := freeParkingOutcome(t, "not-an-object")

	wantErrEqual(t, err, "invalid payload format")
}

func TestFreeParkingRejectsUnparseableAmount(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["amount"] = "one hundred"

	err, _ := freeParkingOutcome(t, payload)

	wantErrContains(t, err, "invalid amount")
}

func TestFreeParkingRejectsMalformedPlayerID(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["playerId"] = "not-an-object-id"

	err, _ := freeParkingOutcome(t, payload)

	wantErrContains(t, err, "invalid player ID")
}

func TestFreeParkingRejectsNegativeAdd(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["amount"] = "-50"
	payload["freeParkingType"] = "ADD"

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a free parking amount has to be at least $1")
}

func TestFreeParkingRejectsNegativeRemove(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["amount"] = "-1000"
	payload["freeParkingType"] = "REMOVE"

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a free parking amount has to be at least $1")
}

func TestFreeParkingRejectsZeroAmount(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["amount"] = "0"

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a free parking amount has to be at least $1")
}

func TestFreeParkingChecksTheAmountBeforeTheFreeParkingType(t *testing.T) {
	payload := validFreeParkingPayload()
	payload["amount"] = "-50"
	payload["freeParkingType"] = "COLLECT"

	err, _ := freeParkingOutcome(t, payload)

	wantErrEqual(t, err, "a free parking amount has to be at least $1")
}

func purchaseOutcome(t *testing.T, payload any) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = NewRoomManager().handlePropertyPurchase(testClient(), Message{
		Type:    "PURCHASE_PROPERTY",
		Payload: payload,
	})
	return err, false
}

func TestPropertyPurchaseRejectsANegativePrice(t *testing.T) {
	payload := validPurchasePayload()
	payload["price"] = float64(-1000)

	err, panicked := purchaseOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a property purchase has to be at least $1")
}

func TestPropertyPurchaseRejectsAZeroPrice(t *testing.T) {
	payload := validPurchasePayload()
	payload["price"] = float64(0)

	err, panicked := purchaseOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a property purchase has to be at least $1")
}

func TestPropertyPurchaseRejectsAFractionalPriceUnderADollar(t *testing.T) {
	payload := validPurchasePayload()
	payload["price"] = float64(0.99)

	err, panicked := purchaseOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the database, got a panic")
	}
	wantErrEqual(t, err, "a property purchase has to be at least $1")
}

func TestPropertyPurchaseChecksThePriceBeforeTheIDs(t *testing.T) {
	payload := validPurchasePayload()
	payload["price"] = float64(-1000)
	payload["buyerId"] = "not-an-object-id"

	err, _ := purchaseOutcome(t, payload)

	wantErrEqual(t, err, "a property purchase has to be at least $1")
}

func TestPropertyPurchaseAcceptsAPriceOfADollar(t *testing.T) {
	payload := validPurchasePayload()
	payload["price"] = float64(1)

	err, panicked := purchaseOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected a $1 price to be accepted and reach the database, got %v", err)
	}
}

func TestPropertyPurchaseAcceptsAFacePrice(t *testing.T) {
	err, panicked := purchaseOutcome(t, validPurchasePayload())

	if !panicked {
		t.Fatalf("expected a valid purchase to reach the database, got %v", err)
	}
}

func TestBankTransactionRejectsNonStringTransactionType(t *testing.T) {
	payload := validBankPayload()
	payload["transactionType"] = float64(1)

	err, panicked := bankTransactionOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection, got a panic")
	}
	wantErrEqual(t, err, "invalid payload: expected string for transactionType")
}

func TestFreeParkingRejectsMissingFreeParkingType(t *testing.T) {
	payload := validFreeParkingPayload()
	delete(payload, "freeParkingType")

	err, panicked := freeParkingOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection, got a panic")
	}
	wantErrEqual(t, err, "invalid payload: expected string for freeParkingType")
}

func TestManagePropertiesRejectsNonStringManagementType(t *testing.T) {
	payload := validManagePayload()
	payload["managementType"] = []any{"HOUSES"}

	err := manageErr(t, payload)

	wantErrEqual(t, err, "invalid payload: expected string for managementType")
}

func TestTransferRejectsNonStringReason(t *testing.T) {
	payload := validTransferPayload()
	payload["reason"] = float64(42)

	err := transferErr(t, payload)

	wantErrEqual(t, err, "invalid payload: expected string for reason")
}

func TestPropertyPurchaseRejectsNonStringBuyerID(t *testing.T) {
	payload := validPurchasePayload()
	payload["buyerId"] = true

	err := purchaseErr(t, payload)

	wantErrEqual(t, err, "invalid payload: expected string for buyerId")
}

func broadcastLogOutput(t *testing.T, message Message) string {
	t.Helper()
	var buf bytes.Buffer
	prevOutput := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prevOutput)
		log.SetFlags(prevFlags)
	}()

	NewRoomManager().Broadcast("ROOM1", message)

	return buf.String()
}

func TestBroadcastRefusesEmptyNotification(t *testing.T) {
	output := broadcastLogOutput(t, Message{
		Type:    "FREE_PARKING",
		Payload: map[string]interface{}{"notification": ""},
	})

	if !strings.Contains(output, "Broadcast refused") {
		t.Fatalf("expected a refusal to be logged, got %q", output)
	}
}

func TestBroadcastSendsNonEmptyNotification(t *testing.T) {
	output := broadcastLogOutput(t, Message{
		Type:    "FREE_PARKING",
		Payload: map[string]interface{}{"notification": "Zach added $100 to Free Parking"},
	})

	if output != "" {
		t.Fatalf("expected no refusal to be logged, got %q", output)
	}
}

func TestBroadcastSendsPayloadWithNoNotificationKey(t *testing.T) {
	output := broadcastLogOutput(t, Message{
		Type:    "SOME_OTHER_EVENT",
		Payload: map[string]interface{}{"playerId": "507f1f77bcf86cd799439012"},
	})

	if output != "" {
		t.Fatalf("expected a payload with no notification key to pass through unrefused, got %q", output)
	}
}

func TestBroadcastRefusesEmptyNotificationInStringMap(t *testing.T) {
	output := broadcastLogOutput(t, Message{
		Type: "PLAYER_LEFT",
		Payload: map[string]string{
			"playerId":     "507f1f77bcf86cd799439012",
			"notification": "",
		},
	})

	if !strings.Contains(output, "Broadcast refused") {
		t.Fatalf("expected a refusal to be logged, got %q", output)
	}
}

func TestBroadcastSendsNonEmptyNotificationInStringMap(t *testing.T) {
	output := broadcastLogOutput(t, Message{
		Type: "PLAYER_LEFT",
		Payload: map[string]string{
			"playerId":     "507f1f77bcf86cd799439012",
			"notification": "Zach has left the game",
		},
	})

	if output != "" {
		t.Fatalf("expected no refusal to be logged, got %q", output)
	}
}

func TestBroadcastRefusesNonStringNotification(t *testing.T) {
	output := broadcastLogOutput(t, Message{
		Type:    "FREE_PARKING",
		Payload: map[string]interface{}{"notification": 42},
	})

	if !strings.Contains(output, "Broadcast refused") {
		t.Fatalf("expected a non-string notification to be refused, got %q", output)
	}
}

func TestBroadcastDoesNotPanicOnNonMapPayload(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Broadcast panicked on a non-map payload: %v", r)
		}
	}()

	output := broadcastLogOutput(t, Message{Type: "ERROR", Payload: "not-a-map"})

	if output != "" {
		t.Fatalf("expected a non-map payload to pass through unrefused, got %q", output)
	}
}

func TestBroadcastDoesNotPanicOnNilPayload(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Broadcast panicked on a nil payload: %v", r)
		}
	}()

	broadcastLogOutput(t, Message{Type: "ERROR", Payload: nil})
}

func TestEmptyNotification(t *testing.T) {
	cases := []struct {
		name         string
		payload      interface{}
		wantEmpty    bool
		wantHasField bool
	}{
		{
			name:         "map[string]interface{} with empty notification",
			payload:      map[string]interface{}{"notification": ""},
			wantEmpty:    true,
			wantHasField: true,
		},
		{
			name:         "map[string]interface{} with non-empty notification",
			payload:      map[string]interface{}{"notification": "Zach sent $50 to Alex for rent"},
			wantEmpty:    false,
			wantHasField: true,
		},
		{
			name:         "map[string]interface{} with no notification key",
			payload:      map[string]interface{}{"playerId": "507f1f77bcf86cd799439012"},
			wantEmpty:    false,
			wantHasField: false,
		},
		{
			name:         "map[string]interface{} with non-string notification",
			payload:      map[string]interface{}{"notification": 42},
			wantEmpty:    true,
			wantHasField: true,
		},
		{
			name:         "map[string]string with empty notification",
			payload:      map[string]string{"notification": ""},
			wantEmpty:    true,
			wantHasField: true,
		},
		{
			name:         "map[string]string with non-empty notification",
			payload:      map[string]string{"notification": "Zach has left the game"},
			wantEmpty:    false,
			wantHasField: true,
		},
		{
			name:         "map[string]string with no notification key",
			payload:      map[string]string{"playerId": "507f1f77bcf86cd799439012"},
			wantEmpty:    false,
			wantHasField: false,
		},
		{
			name:         "non-map payload",
			payload:      "not-a-map",
			wantEmpty:    false,
			wantHasField: false,
		},
		{
			name:         "nil payload",
			payload:      nil,
			wantEmpty:    false,
			wantHasField: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			empty, hasField := emptyNotification(tc.payload)
			if empty != tc.wantEmpty || hasField != tc.wantHasField {
				t.Fatalf("emptyNotification(%#v) = (%v, %v), want (%v, %v)", tc.payload, empty, hasField, tc.wantEmpty, tc.wantHasField)
			}
		})
	}
}

func validKickPayload() map[string]any {
	return map[string]any{
		"roomId":         "507f1f77bcf86cd799439011",
		"targetPlayerId": "507f1f77bcf86cd799439013",
		"disposition":    "BANK",
	}
}

func kickOutcome(t *testing.T, payload any) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = NewRoomManager().handleKickPlayer(testClient(), Message{
		Type:    "KICK_PLAYER",
		Payload: payload,
	})
	return err, false
}

func TestKickRejectsNonObjectPayload(t *testing.T) {
	err, _ := kickOutcome(t, "not-an-object")
	wantErrEqual(t, err, "invalid payload format")
}

func TestKickRejectsMissingRoomID(t *testing.T) {
	payload := validKickPayload()
	delete(payload, "roomId")

	err, _ := kickOutcome(t, payload)
	wantErrEqual(t, err, "invalid payload: expected string for roomId")
}

func TestKickRejectsMalformedRoomID(t *testing.T) {
	payload := validKickPayload()
	payload["roomId"] = "not-an-object-id"

	err, _ := kickOutcome(t, payload)
	wantErrContains(t, err, "invalid room ID")
}

func TestKickRejectsMissingTargetPlayerID(t *testing.T) {
	payload := validKickPayload()
	delete(payload, "targetPlayerId")

	err, _ := kickOutcome(t, payload)
	wantErrEqual(t, err, "invalid payload: expected string for targetPlayerId")
}

func TestKickRejectsNonStringTargetPlayerID(t *testing.T) {
	payload := validKickPayload()
	payload["targetPlayerId"] = 12345

	err, _ := kickOutcome(t, payload)
	wantErrEqual(t, err, "invalid payload: expected string for targetPlayerId")
}

func TestKickRejectsMalformedTargetPlayerID(t *testing.T) {
	payload := validKickPayload()
	payload["targetPlayerId"] = "507f1f77bcf86cd79943901"

	err, _ := kickOutcome(t, payload)
	wantErrContains(t, err, "invalid target player ID")
}

func TestKickRejectsMissingDisposition(t *testing.T) {
	payload := validKickPayload()
	delete(payload, "disposition")

	err, _ := kickOutcome(t, payload)
	wantErrEqual(t, err, "invalid payload: expected string for disposition")
}

func TestKickRejectsNonStringDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = true

	err, _ := kickOutcome(t, payload)
	wantErrEqual(t, err, "invalid payload: expected string for disposition")
}

func TestKickRejectsUnrecognizedDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = "BANKK"

	err, panicked := kickOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid disposition: BANKK")
}

func TestKickRejectsEmptyDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = ""

	err, panicked := kickOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid disposition: ")
}

func TestKickRejectsLowercaseDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = "bank"

	err, panicked := kickOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid disposition: bank")
}

func TestKickAcceptsAuctionDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = "AUCTION"

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected AUCTION to be accepted and reach the database, got %v", err)
	}
}

func TestKickRejectsNonStringSuccessorPlayerID(t *testing.T) {
	payload := validKickPayload()
	payload["successorPlayerId"] = 42

	err, _ := kickOutcome(t, payload)
	wantErrEqual(t, err, "invalid payload: expected string for successorPlayerId")
}

func TestKickRejectsMalformedSuccessorPlayerID(t *testing.T) {
	payload := validKickPayload()
	payload["successorPlayerId"] = "nope"

	err, _ := kickOutcome(t, payload)
	wantErrContains(t, err, "invalid successor player ID")
}

func TestKickRejectsSuccessorEqualToTarget(t *testing.T) {
	payload := validKickPayload()
	payload["successorPlayerId"] = payload["targetPlayerId"]

	err, panicked := kickOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "the successor cannot be the player being removed")
}

func TestKickRejectsBeforeReadingThePlayer(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = "NOPE"

	_, panicked := kickOutcome(t, payload)

	if panicked {
		t.Fatal("handleKickPlayer reached the database before validating the payload")
	}
}

func TestKickAcceptsBankDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = "BANK"

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected BANK to be accepted and reach the database, got %v", err)
	}
}

func TestKickAcceptsFreezeDisposition(t *testing.T) {
	payload := validKickPayload()
	payload["disposition"] = "FREEZE"

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected FREEZE to be accepted and reach the database, got %v", err)
	}
}

func TestKickAcceptsANamedSuccessor(t *testing.T) {
	payload := validKickPayload()
	payload["successorPlayerId"] = "507f1f77bcf86cd799439014"

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected a well-formed successor to be accepted and reach the database, got %v", err)
	}
}

func TestKickAcceptsAnAbsentSuccessor(t *testing.T) {
	payload := validKickPayload()

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected a kick with no successor to reach the database, got %v", err)
	}
}

func TestKickTreatsEmptySuccessorAsAbsent(t *testing.T) {
	payload := validKickPayload()
	payload["successorPlayerId"] = ""

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected an empty successor to read as absent and reach the database, got %v", err)
	}
}

func TestKickTreatsNullSuccessorAsAbsent(t *testing.T) {
	payload := validKickPayload()
	payload["successorPlayerId"] = nil

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected a null successor to read as absent and reach the database, got %v", err)
	}
}

func TestKickAcceptsTheCallerAsTheTarget(t *testing.T) {
	payload := validKickPayload()
	payload["targetPlayerId"] = testClient().PlayerID

	err, panicked := kickOutcome(t, payload)

	if !panicked {
		t.Fatalf("expected a self-kick to be accepted and reach the database, got %v", err)
	}
}

func TestKickNotificationBankArm(t *testing.T) {
	got := kickNotification("Claude", "BANK", "", 0)
	want := "Banker removed Claude from the game. Their properties returned to the Bank."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKickNotificationFreezeArm(t *testing.T) {
	got := kickNotification("Claude", "FREEZE", "", 0)
	want := "Banker removed Claude from the game. Their properties stay where they are."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKickNotificationAuctionArm(t *testing.T) {
	got := kickNotification("Claude", "AUCTION", "", 2)
	want := "Banker removed Claude from the game. Their properties go up for auction."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKickNotificationAuctionArmWithNothingToAuction(t *testing.T) {
	got := kickNotification("Claude", "AUCTION", "", 0)
	want := "Banker removed Claude from the game. They had no properties to auction."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKickNotificationAppendsTheSuccession(t *testing.T) {
	got := kickNotification("Claude", "BANK", "Zach", 0)
	want := "Banker removed Claude from the game. Their properties returned to the Bank. Zach is now the Banker."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKickNotificationSurvivesBroadcastsEmptyGuard(t *testing.T) {
	for _, disposition := range []string{"BANK", "FREEZE", "AUCTION", ""} {
		for _, successor := range []string{"", "Zach"} {
			for _, lotCount := range []int{0, 1, 4} {
				notification := kickNotification("Claude", disposition, successor, lotCount)
				empty, hasField := emptyNotification(map[string]interface{}{
					"notification": notification,
					"playerId":     "507f1f77bcf86cd799439013",
				})
				if !hasField || empty {
					t.Fatalf("disposition %q, successor %q, lots %d: Broadcast would drop %q", disposition, successor, lotCount, notification)
				}
			}
		}
	}
}

func TestKickEventIconIsNotTheBankIcon(t *testing.T) {
	got := eventTypeFor(kickNotification("Claude", "BANK", "", 0))
	want := []string{"#dc2626", "\U0001f6ab"}

	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestKickEventIconHoldsForEveryArmOfTheCopy(t *testing.T) {
	for _, disposition := range []string{"BANK", "FREEZE", "AUCTION"} {
		for _, successor := range []string{"", "Zach"} {
			for _, lotCount := range []int{0, 3} {
				notification := kickNotification("Claude", disposition, successor, lotCount)
				if got := eventTypeFor(notification); got[1] != "\U0001f6ab" {
					t.Fatalf("disposition %q, successor %q, lots %d: got %v for %q", disposition, successor, lotCount, got, notification)
				}
			}
		}
	}
}

func TestEventTypeForLeavesTheExistingArmsAlone(t *testing.T) {
	cases := []struct {
		name         string
		notification string
		want         []string
	}{
		{"banker balance change", "Banker has removed $100 from Claude's balance", []string{"#6366f1", "\U0001f3e6"}},
		{"purchase", "Claude purchased Boardwalk from the Bank", []string{"#10b981", "\U0001f3e0"}},
		{"free parking", "Claude added $200 to Free Parking", []string{"#f59e0b", "\U0001f17f️"}},
		{"transfer", "Claude just sent $50 to Zach for rent", []string{"#3b82f6", "\U0001f4b8"}},
		{"mortgage", "Claude received $110 for mortgaging property", []string{"#ef4444", "\U0001f4c4"}},
		{"unrecognized", "something nobody wrote an arm for", []string{"#6b7280", "ℹ️"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := eventTypeFor(tc.notification)
			if len(got) != len(tc.want) || got[0] != tc.want[0] || got[1] != tc.want[1] {
				t.Fatalf("eventTypeFor(%q) = %v, want %v", tc.notification, got, tc.want)
			}
		})
	}
}

func activePlayer() models.Player {
	return models.Player{Name: "Zach", Balance: 1500, IsActive: true}
}

func removedPlayer() models.Player {
	return models.Player{Name: "Claude", Balance: 1500, IsActive: false}
}

func wantNoRejection(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("expected an active player to be accepted, got %q", err.Error())
	}
}

func TestFreeParkingRefusesARemovedPlayer(t *testing.T) {
	wantErrEqual(t, freeParkingRejection(removedPlayer()), "a removed player cannot use free parking")
}

func TestFreeParkingAcceptsAnActivePlayer(t *testing.T) {
	wantNoRejection(t, freeParkingRejection(activePlayer()))
}

func TestFreeParkingRefusesOnTheFlagAndNotTheBalance(t *testing.T) {
	wantErrEqual(t, freeParkingRejection(models.Player{Name: "Claude", Balance: 99999}), "a removed player cannot use free parking")
	wantNoRejection(t, freeParkingRejection(models.Player{Name: "Zach", Balance: 0, IsActive: true}))
}

func TestManagePropertiesRefusesARemovedPlayer(t *testing.T) {
	wantErrEqual(t, managePropertiesRejection(removedPlayer()), "a removed player cannot manage properties")
}

func TestManagePropertiesAcceptsAnActivePlayer(t *testing.T) {
	wantNoRejection(t, managePropertiesRejection(activePlayer()))
}

func TestBankTransactionRefusesARemovedTarget(t *testing.T) {
	wantErrEqual(t, bankTransactionRejection(removedPlayer()), "that player has been removed from the game")
}

func TestBankTransactionAcceptsAnActiveTarget(t *testing.T) {
	wantNoRejection(t, bankTransactionRejection(activePlayer()))
}

func TestBankTransactionSaysTheSameThingAsTransferDoesAboutARemovedRecipient(t *testing.T) {
	wantErrEqual(t, bankTransactionRejection(removedPlayer()), "that player has been removed from the game")
}

func manageOutcome(t *testing.T, payload any) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = NewRoomManager().handleManageProperties(testClient(), Message{
		Type:    "MANAGE_PROPERTIES",
		Payload: payload,
	})
	return err, false
}

func TestManagePropertiesChecksTheManagementTypeBeforeReadingThePlayer(t *testing.T) {
	payload := validManagePayload()
	payload["managementType"] = "HOUSE"

	err, panicked := manageOutcome(t, payload)

	if panicked {
		t.Fatal("expected a rejection before the player read, got a panic")
	}
	wantErrEqual(t, err, "invalid management type: HOUSE")
}

func managePanicStack(t *testing.T, payload any) (stack string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			stack = string(debug.Stack())
		}
	}()
	NewRoomManager().handleManageProperties(testClient(), Message{
		Type:    "MANAGE_PROPERTIES",
		Payload: payload,
	})
	return ""
}

func TestManagePropertiesReadsThePlayerBeforeTouchingTheDeeds(t *testing.T) {
	stack := managePanicStack(t, validManagePayload())

	if stack == "" {
		t.Fatal("expected a valid payload to reach Mongo and panic on the nil config.DB")
	}
	if !strings.Contains(stack, "controllers.GetPlayer") {
		t.Fatalf("expected the handler to panic at the player read; it got further first:\n%s", stack)
	}
	if strings.Contains(stack, "HandleHouseManagement") {
		t.Fatalf("the deeds were rewritten before the player was read:\n%s", stack)
	}
}
