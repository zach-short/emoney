package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type TransferStatus string

const (
	TransferPending   TransferStatus = "pending"
	TransferCompleted TransferStatus = "completed"
	TransferRejected  TransferStatus = "rejected"
)

type TransferReason string

type Transfer struct {
	ID           bson.ObjectID  `bson:"_id" json:"id"`
	RoomID       bson.ObjectID  `bson:"roomId" json:"roomId"`
	FromPlayerID bson.ObjectID  `bson:"fromPlayerId,omitempty" json:"fromPlayerId,omitempty"`
	ToPlayerID   bson.ObjectID  `bson:"toPlayerId,omitempty" json:"toPlayerId,omitempty"`
	Amount       int            `bson:"amount" json:"amount" validate:"required,gt=0"`
	Reason       string         `bson:"reason" json:"reason" validate:"required"`
	TimeStamp    time.Time      `bson:"timestamp" json:"timestamp"`
	Status       TransferStatus `bson:"status" json:"status"`
	Type         string         `bson:"type" json:"type"`
	DeviceID     string         `bson:"deviceId" json:"deviceId"`
}
