package controllers

import (
	"context"
	"errors"
	"fmt"

	"github.com/zachmshort/emoney-backend/config"
	"github.com/zachmshort/emoney-backend/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Transfer = models.Transfer

func transferRejection(from, to models.Player, amount int) error {
	if amount < 1 {
		// handleTransfer rejects this before PlayerTransfer is ever called, and
		// says why there. Kept here because the floor belongs to the money
		// write rather than to one of its callers: both $inc updates below take
		// their sign from the direction, so a negative amount runs the whole
		// transfer backwards and pays the sender out of the recipient.
		return errors.New("a transfer has to be at least $1")
	}
	if from.ID == to.ID {
		return errors.New("you can't send money to yourself")
	}
	if !from.IsActive {
		// Board row 16, decided 2026-09-17: a removed player may not move
		// money. The kick force-closes their socket and JOIN refuses them
		// (websocket/handler.go), so reaching this needs a frame already in
		// flight - but a payload carries whatever player id it is given, and
		// this is the read that decides.
		return errors.New("a removed player cannot send money")
	}
	if !to.IsActive {
		return errors.New("that player has been removed from the game")
	}
	if from.Balance < amount {
		return fmt.Errorf("insufficient funds: sending $%d is more than the $%d available", amount, from.Balance)
	}
	return nil
}

func PlayerTransfer(transfer Transfer) error {
	session, err := config.DB.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(context.Background())

	err = session.StartTransaction()
	if err != nil {
		return err
	}

	err = mongo.WithSession(context.Background(), session, func(sc context.Context) error {
		playerColl := config.DB.Collection("Player")

		var fromPlayer, toPlayer models.Player
		if err := playerColl.FindOne(sc, bson.M{"_id": transfer.FromPlayerID}).Decode(&fromPlayer); err != nil {
			return fmt.Errorf("failed to get sender details: %w", err)
		}
		if err := playerColl.FindOne(sc, bson.M{"_id": transfer.ToPlayerID}).Decode(&toPlayer); err != nil {
			return fmt.Errorf("failed to get recipient details: %w", err)
		}
		if err := transferRejection(fromPlayer, toPlayer, transfer.Amount); err != nil {
			return err
		}

		fromUpdate := bson.M{"$inc": bson.M{"balance": -transfer.Amount}}
		toUpdate := bson.M{"$inc": bson.M{"balance": transfer.Amount}}

		if err := playerColl.FindOneAndUpdate(sc, bson.M{"_id": transfer.FromPlayerID}, fromUpdate).Err(); err != nil {
			return err
		}

		if err := playerColl.FindOneAndUpdate(sc, bson.M{"_id": transfer.ToPlayerID}, toUpdate).Err(); err != nil {
			return err
		}

		transferColl := config.DB.Collection("Transfer")
		_, err := transferColl.InsertOne(sc, transfer)
		return err
	})

	if err != nil {
		session.AbortTransaction(context.Background())
		return err
	}

	return session.CommitTransaction(context.Background())
}

func BankTransfer(transfer Transfer) error {
	return nil
}

func RequestTransfer(transfer Transfer) error { return nil }
