package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Room struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string        `bson:"name" json:"name"`
	Code        string        `bson:"code" json:"code"`
	FreeParking int           `bson:"freeParking" json:"freeParking"`
	RoomRules   RoomRules     `bson:"roomRules" json:"roomRules"`
	CreatedAt   time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time     `bson:"updatedAt" json:"updatedAt"`
	Auction     *Auction      `bson:"auction,omitempty" json:"auction,omitempty"`
}

type RoomRules struct {
	StartingCash int `bson:"startingCash" json:"startingCash"`
	MaxHouses    int `bson:"maxHouses" json:"maxHouses"`
	MaxHotels    int `bson:"maxHotels" json:"maxHotels"`
}
