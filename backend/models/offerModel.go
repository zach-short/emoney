package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// OfferStatus is the four-state life of an offer. It mirrors the union in
// frontend/types/schema.ts exactly, and nothing checks the two agree (CLAUDE.md,
// "The websocket contract is typed on the frontend only") - change both.
type OfferStatus string

const (
	OfferPending OfferStatus = "PENDING"
	// OfferDenied is an offer the recipient declined - or one the sender
	// withdrew, which lands here too rather than in a fifth state, because the
	// four-state union is the fixed contract and the notification says which.
	OfferDenied    OfferStatus = "DENIED"
	OfferAccepted  OfferStatus = "ACCEPTED"
	OfferCountered OfferStatus = "COUNTERED"
)

// TradeSide is one half of a trade: what one player hands over. An offer has
// two - Offer is what the sender gives, Request is what they want back - and
// either half may be empty, but not both (handleCreateOffer refuses that).
//
// Properties is never nil on a stored document: handleCreateOffer builds it
// with make, so it marshals as [] rather than null and the browser's
// `.length` reads do not have to guard. Amount is whole dollars and may be 0.
type TradeSide struct {
	Properties []bson.ObjectID `bson:"properties" json:"properties"`
	Amount     int             `bson:"amount" json:"amount"`
}

type Offer struct {
	ID           bson.ObjectID  `bson:"_id" json:"id"`
	RoomID       bson.ObjectID  `bson:"roomId" json:"roomId"`
	Status       OfferStatus    `bson:"status" json:"status"`
	FromPlayerID bson.ObjectID  `bson:"fromPlayerId" json:"fromPlayerId"`
	ToPlayerID   bson.ObjectID  `bson:"toPlayerId" json:"toPlayerId"`
	Offer        TradeSide      `bson:"offer" json:"offer"`
	Request      TradeSide      `bson:"request" json:"request"`
	Note         string         `bson:"note" json:"note"`
	CreatedAt    time.Time      `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time      `bson:"updatedAt" json:"updatedAt"`
	CounterOf    *bson.ObjectID `bson:"counterOf" json:"counterOf"`
}
