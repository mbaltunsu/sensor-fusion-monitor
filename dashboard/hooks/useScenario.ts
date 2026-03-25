'use client';
import { useState, useEffect, useCallback } from 'react';

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export type ScenarioObject = {
  id: string;
  label: string;
  type: string;
  active: boolean;
  lat: number;
  lon: number;
  speed: number;
};

export type ScenarioStatus = {
  running: boolean;
  scenario: string;
  tick_count: number;
  objects: ScenarioObject[];
};

export function useScenario() {
  const [status, setStatus] = useState<ScenarioStatus | null>(null);
  const [loading, setLoading] = useState(false);

  const fetchStatus = useCallback(async () => {
    try {
      const r = await fetch(`${API_URL}/api/scenario/status`);
      if (r.ok) setStatus(await r.json());
    } catch {}
  }, []);

  useEffect(() => {
    fetchStatus();
    const interval = setInterval(fetchStatus, 3000);
    return () => clearInterval(interval);
  }, [fetchStatus]);

  const start = useCallback(async () => {
    setLoading(true);
    try {
      await fetch(`${API_URL}/api/scenario/start`, { method: 'POST' });
      await fetchStatus();
    } finally {
      setLoading(false);
    }
  }, [fetchStatus]);

  const stop = useCallback(async () => {
    setLoading(true);
    try {
      await fetch(`${API_URL}/api/scenario/stop`, { method: 'POST' });
      await fetchStatus();
    } finally {
      setLoading(false);
    }
  }, [fetchStatus]);

  const restart = useCallback(async () => {
    setLoading(true);
    try {
      await fetch(`${API_URL}/api/scenario/restart`, { method: 'POST' });
      await fetchStatus();
    } finally {
      setLoading(false);
    }
  }, [fetchStatus]);

  return { status, loading, start, stop, restart };
}
