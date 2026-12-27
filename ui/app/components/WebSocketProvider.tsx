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
  // 폰이 PC 주소로 연 화면에서는 localhost 가 폰 자신이라, 설정된 주소의 localhost 를 화면을 연 주소로 바꾼다
  const pageHost = typeof window !== 'undefined' ? window.location.hostname : '';
  const remotePage = pageHost !== '' && pageHost !== '127.0.0.1' && !pageHost.endsWith('localhost');
  const envUrl = remotePage
    ? process.env.NEXT_PUBLIC_WS_URL?.replace('//localhost', `//${pageHost}`)
    : process.env.NEXT_PUBLIC_WS_URL;
  const baseUrl = envUrl
    || (typeof window !== 'undefined'
      ? `${window.location.protocol === 'https:' ? 'wss' : 'ws'}://${window.location.host}/ws`
      : 'ws://localhost:8080/ws');
  const wsData = useGlobalWebSocket(baseUrl);

  return (
    <WebSocketContext.Provider value={wsData}>
      {children}
    </WebSocketContext.Provider>
  );
};

export const useWS = () => useContext(WebSocketContext);
