package controllers

import (
	"testing"

	"github.com/zachmshort/emoney-backend/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func forSale(name string, price int) models.Property {
	return models.Property{ID: bson.NewObjectID(), Name: name, Price: price}
}

func owned(name string, price int) models.Property {
	p := forSale(name, price)
	p.PlayerID = bson.NewObjectID()
	return p
}

func TestPurchaseRejectionAcceptsAnAffordablePurchase(t *testing.T) {
	if err := propertyPurchaseRejection(active(500), forSale("Boardwalk", 400), 400); err != nil {
		t.Fatalf("expected no rejection, got %q", err)
	}
}

func TestPurchaseRejectionAcceptsSpendingTheWholeBalance(t *testing.T) {
	if err := propertyPurchaseRejection(active(400), forSale("Boardwalk", 400), 400); err != nil {
		t.Fatalf("expected no rejection, got %q", err)
	}
}

func TestPurchaseRejectionRefusesAnUnaffordablePurchase(t *testing.T) {
	err := propertyPurchaseRejection(active(399), forSale("Boardwalk", 400), 400)

	wantRejection(t, err, "insufficient funds: buying Boardwalk for $400 is more than the $399 available")
}

func TestPurchaseRejectionRefusesANegativePrice(t *testing.T) {
	err := propertyPurchaseRejection(active(500), forSale("Boardwalk", 400), -1000)

	wantRejection(t, err, "a property purchase has to be at least $1")
}

func TestPurchaseRejectionRefusesZero(t *testing.T) {
	err := propertyPurchaseRejection(active(500), forSale("Boardwalk", 400), 0)

	wantRejection(t, err, "a property purchase has to be at least $1")
}

func TestPurchaseRejectionRefusesARemovedBuyer(t *testing.T) {
	err := propertyPurchaseRejection(removed(500), forSale("Boardwalk", 400), 400)

	wantRejection(t, err, "a removed player cannot buy property")
}

func TestPurchaseRejectionRefusesADeedThatIsAlreadyOwned(t *testing.T) {
	err := propertyPurchaseRejection(active(500), owned("Boardwalk", 400), 400)

	wantRejection(t, err, "Boardwalk has already been bought")
}

func TestPurchaseRejectionReadsOwnershipOffTheZeroValue(t *testing.T) {
	// What "still for sale" means in Go, pinned: the zero ObjectID and nothing
	// else. An unowned deed is stored as `playerId: null` or with no playerId at
	// all, and the driver decodes both into the zero value
	// (bson/bsoncodec/default_value_decoders.go has an explicit Null case for
	// ObjectID). A check written against nil, or against a pointer, would not
	// see either of them.
	var unowned models.Property
	if !unowned.PlayerID.IsZero() {
		t.Fatal("a decoded-null playerId is supposed to be the zero ObjectID")
	}
	if err := propertyPurchaseRejection(active(500), unowned, 400); err != nil {
		t.Fatalf("expected an unowned deed to be accepted, got %q", err)
	}
}

func TestPurchaseRejectionReportsThePriceBeforeTheBuyer(t *testing.T) {
	err := propertyPurchaseRejection(removed(500), owned("Boardwalk", 400), -1000)

	wantRejection(t, err, "a property purchase has to be at least $1")
}

func TestPurchaseRejectionReportsTheRemovalBeforeTheDeed(t *testing.T) {
	err := propertyPurchaseRejection(removed(500), owned("Boardwalk", 400), 400)

	wantRejection(t, err, "a removed player cannot buy property")
}

func TestPurchaseRejectionReportsTheDeedBeforeTheBalance(t *testing.T) {
	err := propertyPurchaseRejection(active(0), owned("Boardwalk", 400), 400)

	wantRejection(t, err, "Boardwalk has already been bought")
}
