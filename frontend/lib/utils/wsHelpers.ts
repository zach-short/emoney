const getWsUrl = (roomCode: string) => {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const { protocol: apiProtocol, host: apiHost } = new URL(apiUrl);

  const protocol = apiProtocol === "https:" ? "wss" : "ws";
  const host = process.env.NEXT_PUBLIC_API_URL_NO_PREFIX ?? apiHost;

  return `${protocol}://${host}/v1/ws/room/${roomCode}`;
};

export { getWsUrl };
