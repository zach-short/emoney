"use client";
import { EventHistory, Offer, OfferNoID, Player, Room } from "@/types/schema";
import { use, useEffect, useEffectEvent, useRef, useState } from "react";
import RoomView from "@/components/room/room.client";
import { getWsUrl } from "@/lib/utils/wsHelpers";
import { useStoredPlayerId } from "@/hooks/use-stored-player-id";
import { toast } from "sonner";
import { sendMessage } from "@/lib/utils/sendWsMessage";
import {
  KickPlayerPayload,
  ManagePropertiesPayload,
  RespondOfferPayload,
} from "@/types/payloads";
import { BidPlaced } from "@/types/events";
import { LiveBid } from "@/components/room/auction-bar";
import { usePublicFetch } from "@/hooks/use-public-fetch";
import { roomApi } from "@/lib/utils/api.service";
import DataState from "@/components/containers/data-state";

interface WebSocketMessage {
  type: string;
  // Go sends `Message{Type string, Payload interface{}}` and builds each payload at the
  // send site, so the shape is per-type and nothing checks the two sides agree. Every
  // broadcast type sends an object carrying `notification`; `ERROR` alone sends the bare
  // error string (`backend/websocket/handler.go:116-121`).
  payload: { notification?: string } | string;
}

type BidPlacedPayload = Omit<BidPlaced, "type">;

type PlayerJoinedPayload = { playerId?: string };

const ROOM_REFRESH_FAILED = "Couldn't refresh the room. Retrying…";
const ROOM_REFRESH_FAILED_TOAST_ID = "room-refresh-failed";

const toastRoomRefreshFailed = () => {
  toast.error(ROOM_REFRESH_FAILED, {
    id: ROOM_REFRESH_FAILED_TOAST_ID,
    duration: 4000,
    position: "top-center",
    className: `font-semibold text-sm text-center`,
  });
};

const RoomPage = ({ params }: { params: Promise<{ code: string }> }) => {
  const { code } = use(params);
  const [initialLoadComplete, setInitialLoadComplete] = useState(false);

  const ws = useRef<WebSocket | null>(null);
  const storedPlayerId = useStoredPlayerId(code);

  const [liveBid, setLiveBid] = useState<LiveBid | null>(null);

  const {
    data: playersData,
    error: playersError,
    loading: playersLoading,
    refetch: refetchPlayers,
  } = usePublicFetch(roomApi.getPlayers, {
    resourceParams: [code],
    dependencies: [code, storedPlayerId],
    enabled: !!code && !!storedPlayerId,
    onRefetchError: toastRoomRefreshFailed,
  });

  const {
    data: propertiesData,
    error: propertiesError,
    loading: propertiesLoading,
    refetch: refetchProperties,
  } = usePublicFetch(roomApi.getProperties, {
    resourceParams: [code],
    dependencies: [code],
    enabled: !!code,
    onRefetchError: toastRoomRefreshFailed,
  });

  const { data: offersData, refetch: refetchOffers } = usePublicFetch<{
    offers: Offer[];
  }>(roomApi.getOffers, {
    resourceParams: [code, storedPlayerId],
    dependencies: [code, storedPlayerId],
    enabled: !!code && !!storedPlayerId,
  });

  const player: Player | null =
    playersData?.players?.find((p: Player) => p.id === storedPlayerId) || null;
  const otherPlayers: Player[] =
    playersData?.players?.filter((p: Player) => p.id !== storedPlayerId) || [];
  const room: Room | undefined = playersData?.room;
  const eventHistory: EventHistory[] = playersData?.eventHistory || [];
  const offers: Offer[] = offersData?.offers || [];

  const handleCreateOffer = (offer: OfferNoID) => {
    if (!player?.id || !room?.id) return;

    sendMessage(ws.current, "CREATE_OFFER", {
      type: "CREATE_OFFER",
      roomId: room.id,
      fromPlayerId: offer.fromPlayerId,
      toPlayerId: offer.toPlayerId,
      offer: {
        properties: offer.offer.properties ?? [],
        amount: Math.floor(offer.offer.amount ?? 0),
      },
      request: {
        properties: offer.request.properties ?? [],
        amount: Math.floor(offer.request.amount ?? 0),
      },
      note: offer.note ?? "",
      counterOf: offer.counterOf ?? undefined,
    });
  };

  const handleRespondOffer = (
    offerId: string,
    response: RespondOfferPayload["response"],
  ) => {
    if (!player?.id || !room?.id) return;

    sendMessage(ws.current, "RESPOND_OFFER", {
      type: "RESPOND_OFFER",
      roomId: room.id,
      offerId,
      playerId: player.id,
      response,
    });
  };

  const handleBankerTransaction = (
    amount: string,
    targetPlayerId: string,
    transactionType: "BANKER_ADD" | "BANKER_REMOVE",
  ) => {
    if (!player?.id || !room?.id) return;

    sendMessage(ws.current, "BANKER_TRANSACTION", {
      type: "BANKER_TRANSACTION",
      amount,
      fromPlayerId: player.id,
      toPlayerId: targetPlayerId,
      transactionType,
      roomId: room.id,
    });
  };

  const handleKickPlayer = (
    targetPlayerId: string,
    disposition: KickPlayerPayload["disposition"],
    successorPlayerId?: string,
  ) => {
    if (!player?.id || !room?.id) return;

    sendMessage(ws.current, "KICK_PLAYER", {
      type: "KICK_PLAYER",
      roomId: room.id,
      targetPlayerId,
      disposition,
      successorPlayerId,
    });
  };

  const handlePlaceBid = (propertyId: string, amount: number) => {
    if (!player?.id || !room?.id) return;

    sendMessage(ws.current, "PLACE_BID", {
      type: "PLACE_BID",
      roomId: room.id,
      propertyId,
      bidderId: player.id,
      amount,
    });
  };

  const handleCloseAuction = (propertyId: string, kickedPlayerId: string) => {
    if (!player?.id || !room?.id) return;

    sendMessage(ws.current, "CLOSE_AUCTION", {
      type: "CLOSE_AUCTION",
      roomId: room.id,
      playerId: player.id,
      propertyId,
      kickedPlayerId,
    });
  };

  const handlePurchaseProperty = (
    propertyId: string,
    buyerId: string,
    price: number,
  ) => {
    sendMessage(ws.current, "PURCHASE_PROPERTY", {
      type: "PURCHASE_PROPERTY",
      propertyId,
      buyerId,
      price,
      roomId: code,
    });
  };

  const handleWebSocketNotification = useEffectEvent(
    (message: WebSocketMessage) => {
      const text =
        typeof message.payload === "string"
          ? message.payload
          : message.payload.notification;

      if (message.type === "ERROR") {
        toast.error(text || "Something went wrong", {
          duration: 4000,
          position: "top-center",
          className: `font-semibold text-sm text-center`,
        });
        return;
      }

      if (message.type === "BID_PLACED") {
        const bid = message.payload as BidPlacedPayload;

        if (room?.auction && bid?.propertyId === room.auction.propertyId) {
          setLiveBid({
            kickedPlayerId: room.auction.kickedPlayerId,
            propertyId: bid.propertyId,
            bidderId: bid.bidderId,
            amount: bid.amount,
          });
          return;
        }

        refetchPlayers();
        return;
      }

      toast.success(text, {
        duration: 4000,
        icon: getIconForType(message.type),
        position: "top-center",
        className: `font-semibold text-sm text-center`,
      });

      refetchOffers();

      const joinedId =
        message.type === "PLAYER_JOINED"
          ? (message.payload as PlayerJoinedPayload)?.playerId
          : undefined;
      const isRejoin =
        !!joinedId &&
        joinedId !== storedPlayerId &&
        !!playersData?.players?.some((p: Player) => p.id === joinedId);

      if (
        !(
          [
            "OFFER_RECEIVED",
            "OFFER_SENT",
            "OFFER_RESOLVED",
            "PLAYER_LEFT",
          ].includes(message.type) || isRejoin
        )
      ) {
        refetchPlayers();
      }

      if (
        [
          "PURCHASE_PROPERTY",
          "MANAGE_PROPERTIES",
          "PLAYER_KICKED",
          "AUCTION_LOT_CLOSED",
        ].includes(message.type)
      ) {
        refetchProperties();
      }
    },
  );

  const resyncRoom = useEffectEvent(() => {
    refetchPlayers();
    refetchProperties();
    refetchOffers();
  });

  const handleFreeParkingAction = (
    amount: string,
    freeParkingType: "ADD" | "REMOVE",
    playerId: string,
  ) => {
    if (!room?.id) return;

    sendMessage(ws.current, "FREE_PARKING", {
      type: "FREE_PARKING",
      freeParkingType,
      amount,
      playerId,
      roomId: room.id,
    });
  };

  const handleManageProperties = (
    amount: number,
    managementType: ManagePropertiesPayload["managementType"],
    properties: { propertyId: string; count?: number }[],
    playerId: string,
  ) => {
    if (!room?.id) return;

    sendMessage(ws.current, "MANAGE_PROPERTIES", {
      managementType,
      playerId,
      properties,
      roomId: room.id,
      amount,
    });
  };

  const handleTransfer = (
    amount: string,
    transferType:
      | "SEND"
      | "REQUEST"
      | "ADD"
      | "SUBTRACT"
      | "BANKER_ADD"
      | "BANKER_REMOVE",
    transferDetails: {
      fromPlayerId?: string;
      toPlayerId?: string;
      reason: string;
      roomId: string;
    },
  ) => {
    sendMessage(ws.current, "TRANSFER", {
      type: "TRANSFER",
      amount,
      transferType: transferType,
      fromPlayerId: transferDetails.fromPlayerId,
      toPlayerId: transferDetails.toPlayerId,
      reason: transferDetails.reason,
      roomId: transferDetails.roomId,
    });
  };

  useEffect(() => {
    if (!storedPlayerId) {
      toast.error("No player found for this room");
      return;
    }

    let disposed = false;
    let reconnectTimer: ReturnType<typeof setTimeout> | undefined;

    const connect = () => {
      if (disposed || ws.current?.readyState === WebSocket.OPEN) return;

      const socket = new WebSocket(getWsUrl(code));
      ws.current = socket;

      socket.onopen = () => {
        sendMessage(socket, "JOIN", { playerId: storedPlayerId });
        resyncRoom();
      };

      socket.onerror = (error) => {
        console.error("WebSocket error:", error);
      };

      socket.onclose = () => {
        if (disposed) return;
        reconnectTimer = setTimeout(connect, 1000);
      };

      socket.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
          handleWebSocketNotification(message);
        } catch (error) {
          console.error("Error processing WebSocket message:", error);
        }
      };
    };

    connect();

    return () => {
      disposed = true;
      clearTimeout(reconnectTimer);
      ws.current?.close();
      ws.current = null;
    };
  }, [code, storedPlayerId]);

  const isLoading = playersLoading || propertiesLoading;
  const error = playersError || propertiesError;

  const combinedData =
    playersData && propertiesData
      ? {
        players: playersData,
        properties: propertiesData,
      }
      : null;

  if (!initialLoadComplete && playersData && propertiesData) {
    setInitialLoadComplete(true);
  }

  return (
    <DataState
      data={combinedData}
      // Not just "hasn't succeeded yet": a read that has definitively failed
      // (its own `error` is set) has to end `loading` too, or `DataState` --
      // which checks `loading` before `error` -- spins forever on a first
      // attempt that 404s or drops the network, with no way to reach
      // `Fallback`'s retry. `usePublicFetch` only sets `error` for a failure
      // before that read's first success (D4 leaves it null after), so this
      // cannot mask the post-latch retry-with-toast behavior below, and a
      // slow-but-eventually-successful start is unaffected since `error`
      // stays null throughout it.
      loading={!initialLoadComplete && !error}
      error={error}
      refetch={() => {
        refetchPlayers();
        refetchProperties();
      }}
    >
      {() =>
        room &&
        player && (
          <RoomView
            room={room}
            loading={isLoading}
            currentPlayer={player}
            otherPlayers={otherPlayers}
            availableProperties={propertiesData?.availableProperties || []}
            eventHistory={eventHistory}
            onTransfer={handleTransfer}
            onPurchaseProperty={handlePurchaseProperty}
            onFreeParkingAction={handleFreeParkingAction}
            onBankerTransaction={handleBankerTransaction}
            onManageProperties={handleManageProperties}
            onKickPlayer={handleKickPlayer}
            offers={offers}
            onCreateOffer={handleCreateOffer}
            onRespondOffer={handleRespondOffer}
            liveBid={liveBid}
            onPlaceBid={handlePlaceBid}
            onCloseAuction={handleCloseAuction}
          />
        )
      }
    </DataState>
  );
};

export default RoomPage;

const getIconForType = (type: string) => {
  switch (type) {
    case "PLAYER_JOINED":
      return "🧍";
    case "PLAYER_LEFT":
      return "🧍";
    case "BANKER_TRANSACTION":
      return "🏦";
    case "PROPERTY_CHANGE":
      return "🧾";
    case "TRANSFER":
      return "💵";
    case "MANAGE_PROPERTIES":
      return "🏠";
    case "PLAYER_KICKED":
      return "🚫";
    case "OFFER_RECEIVED":
    case "OFFER_SENT":
    case "OFFER_RESOLVED":
    case "OFFER_ACCEPTED":
      return "🤝";
    default:
      return "ℹ️";
  }
};
