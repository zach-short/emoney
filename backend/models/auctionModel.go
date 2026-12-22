package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Auction is one live auction of one kicked player's estate. It lives on the
// Room document rather than in RoomManager (design D18) for two reasons that
// in-memory state cannot give: a client that reconnects mid-auction learns the
// current high bid, because every client already refetches the whole room on
// every broadcast (GET /rooms/:code/players returns the Room document whole,
// controllers/playerControllers.go), so the auction reaches every screen with
// no new REST route; and the backend is one process deployed by hand with no
// drain, so an in-memory auction would vanish silently on every deploy.
//
// A Room carries at most one of these at a time. Room.Auction is a pointer and
// is absent on a room with no auction running; handleKickPlayer's write is
// conditional on that absence, which is what stops a second AUCTION kick from
// clobbering a running one.
//
// Exactly one deed is open at a time, in board order, and the banker advances
// (D16): PropertyID is the open lot and Queue holds the deeds still to come,
// already sorted by Property.PropertyIndex when the auction was created.
type Auction struct {
	KickedPlayerID bson.ObjectID `bson:"kickedPlayerId" json:"kickedPlayerId"`

	PropertyID bson.ObjectID `bson:"propertyId" json:"propertyId"`

	Queue []bson.ObjectID `bson:"queue" json:"queue"`

	HighBid int `bson:"highBid" json:"highBid"`

	// HighBidderID is who placed HighBid, or nil when nobody has bid yet. A
	// pointer rather than a zero ObjectID: the zero value serialises as
	// "000000000000000000000000", which a client would have to know to treat
	// as "nobody". nil serialises as null, and no omitempty, so the key is
	// always present on the wire.
	HighBidderID *bson.ObjectID `bson:"highBidderId" json:"highBidderId"`

	LotCount int `bson:"lotCount" json:"lotCount"`
}
