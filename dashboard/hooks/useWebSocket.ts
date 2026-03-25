'use client';

import { useEffect, useRef, useState, useCallback } from 'react';

export type WSEnvelope = {
  type: 'track_update' | 'alert' | 'sensor_status' | 'ping';
  timestamp: string;
  payload: unknown;
};

type MessageHandler = (envelope: WSEnvelope) => void;

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

function toWsUrl(apiUrl: string): string {
  return apiUrl.replace(/^http/, 'ws') + '/ws';
}

const MAX_BACKOFF_MS = 30_000;

export function useWebSocket() {
  const [connected, setConnected] = useState(false);
  const [lastMessage, setLastMessage] = useState<WSEnvelope | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const handlersRef = useRef<Map<string, Set<MessageHandler>>>(new Map());
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const backoffRef = useRef(1000);
  const unmountedRef = useRef(false);

  const connect = useCallback(() => {
    if (unmountedRef.current) return;

    const url = toWsUrl(API_URL);
    let ws: WebSocket;

    try {
      ws = new WebSocket(url);
    } catch {
      scheduleReconnect();
      return;
    }

    wsRef.current = ws;

    ws.onopen = () => {
      if (unmountedRef.current) return;
      setConnected(true);
      backoffRef.current = 1000;
    };

    ws.onmessage = (event: MessageEvent) => {
      if (unmountedRef.current) return;
      let envelope: WSEnvelope;
      try {
        envelope = JSON.parse(event.data as string) as WSEnvelope;
      } catch {
        return;
      }
      setLastMessage(envelope);
      const handlers = handlersRef.current.get(envelope.type);
      if (handlers) {
        handlers.forEach((fn) => fn(envelope));
      }
    };

    ws.onerror = () => {
      ws.close();
    };

    ws.onclose = () => {
      if (unmountedRef.current) return;
      setConnected(false);
      scheduleReconnect();
    };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  function scheduleReconnect() {
    if (unmountedRef.current) return;
    const delay = Math.min(backoffRef.current, MAX_BACKOFF_MS);
    backoffRef.current = Math.min(backoffRef.current * 2, MAX_BACKOFF_MS);
    reconnectTimeoutRef.current = setTimeout(connect, delay);
  }

  const on = useCallback((type: WSEnvelope['type'], handler: MessageHandler) => {
    const handlers = handlersRef.current.get(type) ?? new Set();
    handlers.add(handler);
    handlersRef.current.set(type, handlers);
    return () => {
      handlers.delete(handler);
    };
  }, []);

  useEffect(() => {
    unmountedRef.current = false;
    connect();
    return () => {
      unmountedRef.current = true;
      if (reconnectTimeoutRef.current) clearTimeout(reconnectTimeoutRef.current);
      wsRef.current?.close();
    };
  }, [connect]);

  return { connected, lastMessage, on };
}
