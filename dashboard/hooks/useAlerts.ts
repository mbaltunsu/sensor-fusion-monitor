'use client';

import { useEffect, useState, useCallback } from 'react';
import { useWebSocket } from './useWebSocket';

export type Alert = {
  id: string;
  severity: 'critical' | 'warning' | 'info';
  message: string;
  track_id?: string;
  timestamp: string;
};

const MAX_ALERTS = 50;
const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export function useAlerts() {
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const { on } = useWebSocket();

  useEffect(() => {
    fetch(`${API_URL}/api/alerts`)
      .then((r) => r.json())
      .then((data: Alert[]) => {
        if (!Array.isArray(data)) return;
        setAlerts(data.slice(0, MAX_ALERTS));
      })
      .catch(() => {});
  }, []);

  const prependAlert = useCallback((alert: Alert) => {
    setAlerts((prev) => [alert, ...prev].slice(0, MAX_ALERTS));
  }, []);

  useEffect(() => {
    const off = on('alert', (envelope) => {
      const alert = envelope.payload as Alert;
      if (alert?.id) prependAlert(alert);
    });
    return off;
  }, [on, prependAlert]);

  return { alerts };
}
