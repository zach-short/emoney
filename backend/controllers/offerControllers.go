package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zachmshort/emoney-backend/config"
	"github.com/zachmshort/emoney-backend/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func GetPendingOffers(c *gin.Context) {
	code := c.Param("code")
	playerIdStr := c.Query("playerId")

	playerObjID, err := bson.ObjectIDFromHex(playerIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid player ID"})
		return
	}

	var room models.Room
	if err := config.DB.Collection("Room").FindOne(c, bson.M{"code": code}).Decode(&room); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	// make, not var: cursor.All keeps a non-nil empty slice non-nil, so a
	// player with no offers gets [] rather than null and the browser's
	// .filter and .length need no guard.
	offers := make([]models.Offer, 0)
	cursor, err := config.DB.Collection("Offer").Find(c,
		bson.M{
			"roomId": room.ID,
			"status": models.OfferPending,
			"$or": []bson.M{
				{"fromPlayerId": playerObjID},
				{"toPlayerId": playerObjID},
			},
		},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get offers"})
		return
	}
	if err := cursor.All(c, &offers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode offers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"offers": offers})
}

func EnsureOfferIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := config.DB.Collection("Offer").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "toPlayerId", Value: 1}, {Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "fromPlayerId", Value: 1}, {Key: "status", Value: 1}}},
	})
	return err
}
