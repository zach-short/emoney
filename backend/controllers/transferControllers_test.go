package controllers

import (
	"testing"

	"github.com/zachmshort/emoney-backend/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func active(balance int) models.Player {
	return models.Player{ID: bson.NewObjectID(), IsActive: true, Balance: balance}
}

func removed(balance int) models.Player {
	return models.Player{ID: bson.NewObjectID(), IsActive: false, Balance: balance}
}

func TestTransferRejectionAcceptsAnAffordableSend(t *testing.T) {
	if err := transferRejection(active(500), active(0), 100); err != nil {
		t.Fatalf("expected no rejection, got %q", err)
	}
}

func TestTransferRejectionAcceptsSpendingTheWholeBalance(t *testing.T) {
	if err := transferRejection(active(500), active(0), 500); err != nil {
		t.Fatalf("expected no rejection, got %q", err)
	}
}

func TestTransferRejectionRefusesAnUnaffordableSend(t *testing.T) {
	err := transferRejection(active(499), active(0), 500)

	wantRejection(t, err, "insufficient funds: sending $500 is more than the $499 available")
}

func TestTransferRejectionRefusesANegativeAmount(t *testing.T) {
	err := transferRejection(active(500), active(0), -100)

	wantRejection(t, err, "a transfer has to be at least $1")
}

func TestTransferRejectionRefusesZero(t *testing.T) {
	err := transferRejection(active(500), active(0), 0)

	wantRejection(t, err, "a transfer has to be at least $1")
}

func TestTransferRejectionRefusesASelfTransfer(t *testing.T) {
	self := active(500)
	err := transferRejection(self, self, 100)

	wantRejection(t, err, "you can't send money to yourself")
}

func TestTransferRejectionRefusesARemovedSender(t *testing.T) {
	err := transferRejection(removed(500), active(0), 100)

	wantRejection(t, err, "a removed player cannot send money")
}

func TestTransferRejectionRefusesARemovedRecipient(t *testing.T) {
	err := transferRejection(active(500), removed(0), 100)

	wantRejection(t, err, "that player has been removed from the game")
}

func TestTransferRejectionReportsTheAmountBeforeTheSender(t *testing.T) {
	err := transferRejection(removed(500), active(0), -100)

	wantRejection(t, err, "a transfer has to be at least $1")
}

func TestTransferRejectionReportsTheRemovalBeforeTheBalance(t *testing.T) {
	err := transferRejection(removed(0), active(0), 100)

	wantRejection(t, err, "a removed player cannot send money")
}

func TestTransferRejectionReportsTheAmountBeforeASelfTransfer(t *testing.T) {
	self := active(500)
	err := transferRejection(self, self, -100)

	wantRejection(t, err, "a transfer has to be at least $1")
}

func TestTransferRejectionReportsASelfTransferBeforeTheSenderIsActive(t *testing.T) {
	self := removed(500)
	err := transferRejection(self, self, 100)

	wantRejection(t, err, "you can't send money to yourself")
}

func wantRejection(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected rejection %q, got nil", want)
	}
	if err.Error() != want {
		t.Fatalf("expected rejection %q, got %q", want, err.Error())
	}
}
