"use client";

import React, { createContext, useContext } from "react";
import { useGlobalWebSocket, WsMessage } from "@/lib/wsClient";

type WsContextValue = {
  ws: WebSocket | null;
  subscribe: (fn: (msg: WsMessage) => void) => () => void;
  isOpen: boolean;
};

const WebSocketContext = createContext<WsContextValue>(null!);

export const WebSocketProvider = ({
  children,
}: {
  children: React.ReactNode;
}) => {
  // 화면을 연 주소의 서버에 붙는다. Next 개발 서버(:3000)는 웹소켓을 넘겨 주지 않으므로 같은 주소의 Go 서버(:8080)로 간다
  const baseUrl = typeof window !== 'undefined'
    ? `${window.location.protocol === 'https:' ? 'wss' : 'ws'}://${
        window.location.port === '3000' ? `${window.location.hostname}:8080` : window.location.host
      }/ws`
    : 'ws://localhost:8080/ws';
  const wsData = useGlobalWebSocket(baseUrl);

  return (
    <WebSocketContext.Provider value={wsData}>
      {children}
    </WebSocketContext.Provider>
  );
};

export const useWS = () => useContext(WebSocketContext);
