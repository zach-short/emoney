export type Room = {
  id: string;
  name: string;
  // The API serialises this as `code` (backend/models/roomModel.go). Calling it
  // `roomCode` here typechecked fine and was always undefined at runtime, which
  // is why the menu's Room Code row rendered blank and copied "undefined".
  code: string;
  bankerId: string;
  createdAt: Date;
  isActive: boolean;
  freeParking: number;
  auction?: Auction;
};

export type Auction = {
  kickedPlayerId: string;
  propertyId: string;
  queue: string[];
  highBid: number;
  highBidderId: string | null;
  lotCount: number;
};

export type Player = {
  id: string;
  roomId: string;
  deviceId: string;
  name: string;
  color: string;
  balance: number;
  isActive: boolean;
  isBanker: boolean;
  properties?: Property[];
};

export type Property = {
  id: string;
  roomId: string;
  playerId: string;
  name: string;
  color: string;
  price: number;
  group: string;
  developmentLevel: number;
  images: string[];
  isMortgaged: boolean;
  rentPrices: number[];
  houseCost?: number;
  propertyIndex: number;
};

export type Transfer = {
  id: string;
  roomId: string;
  fromPlayerId: string | null;
  toPlayerId: string | null;
  amount: number;
  reason: string;
  timestamp: Date;
  status: string;
};

export type EventHistory = {
  id: string;
  roomId: string;
  event: string;
  timestamp: Date;
  eventType: string[];
};

export type Trade = {
  properties?: string[];
  amount?: number;
};

export type OfferStatus = "PENDING" | "DENIED" | "ACCEPTED" | "COUNTERED";

export type Offer = {
  id: string;
  roomId: string;
  status: OfferStatus;
  fromPlayerId: string;
  toPlayerId: string;
  offer: Trade;
  request: Trade;
  createdAt: Date;
  updatedAt: Date;
  note?: string;
  counterOf?: string | null;
};

export type OfferNoID = Omit<Offer, "id">;
