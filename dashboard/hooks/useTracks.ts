'use client';

import { useEffect, useRef, useState, useCallback } from 'react';
import { useWebSocket } from './useWebSocket';

export type Track = {
  id: string;
  object_id?: string;
  label?: string;
  sources: string[];
  fused_lat: number;
  fused_lon: number;
  fused_altitude: number;
  confidence: number;
  heading: number;
  speed: number;
  classification: string;
  last_seen: string;
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export function useTracks() {
  const [tracksMap, setTracksMap] = useState<Map<string, Track>>(new Map());
  const { on } = useWebSocket();
  const mapRef = useRef<Map<string, Track>>(new Map());

  const upsertTrack = useCallback((track: Track) => {
    mapRef.current = new Map(mapRef.current).set(track.id, track);
    setTracksMap(new Map(mapRef.current));
  }, []);

  useEffect(() => {
    fetch(`${API_URL}/api/tracks`)
      .then((r) => r.json())
      .then((data: Track[]) => {
        if (!Array.isArray(data)) return;
        const m = new Map<string, Track>();
        data.forEach((t) => m.set(t.id, t));
        mapRef.current = m;
        setTracksMap(new Map(m));
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    const off = on('track_update', (envelope) => {
      const track = envelope.payload as Track;
      if (track?.id) upsertTrack(track);
    });
    return off;
  }, [on, upsertTrack]);

  const tracks = Array.from(tracksMap.values());

  const getTrack = useCallback(
    (id: string) => mapRef.current.get(id),
    []
  );

  return { tracks, getTrack };
}
