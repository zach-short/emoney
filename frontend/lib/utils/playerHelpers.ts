export interface PlayerGame {
  roomCode: string;
  playerId: string;
}

const hasStorage = () => typeof window !== "undefined" && !!window.localStorage;

export const playerStore = {
  setPlayerIdForRoom(roomCode: string, playerId: string) {
    if (!hasStorage()) return;
    localStorage.setItem(`room_${roomCode}_playerId`, playerId);
  },

  getPlayerIdForRoom(roomCode: string): string | null {
    if (!hasStorage()) return null;
    return localStorage.getItem(`room_${roomCode}_playerId`);
  },

  clearPlayerDataForRoom(roomCode: string) {
    if (!hasStorage()) return;
    localStorage.removeItem(`room_${roomCode}_playerId`);
  },

  clearAllPlayerData() {
    if (!hasStorage()) return;
    Object.keys(localStorage).forEach((key) => {
      if (key.startsWith("room_") && key.endsWith("_playerId")) {
        localStorage.removeItem(key);
      }
    });
  },
};
