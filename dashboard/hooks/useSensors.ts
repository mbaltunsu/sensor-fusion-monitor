'use client';

import { useEffect, useState, useCallback } from 'react';
import { useWebSocket } from './useWebSocket';

export type SensorStatus = {
  type: string;
  avg_confidence: number;
  last_seen: string;
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export function useSensors() {
  const [sensors, setSensors] = useState<SensorStatus[]>([]);
  const { on } = useWebSocket();

  const fetchSensors = useCallback(() => {
    fetch(`${API_URL}/api/sensors/status`)
      .then((r) => r.json())
      .then((data: SensorStatus[]) => {
        if (!Array.isArray(data)) return;
        setSensors(data);
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    fetchSensors();
  }, [fetchSensors]);

  useEffect(() => {
    const off = on('sensor_status', (envelope) => {
      const data = envelope.payload as SensorStatus[];
      if (Array.isArray(data)) {
        setSensors(data);
      } else {
        fetchSensors();
      }
    });
    return off;
  }, [on, fetchSensors]);

  return { sensors };
}
