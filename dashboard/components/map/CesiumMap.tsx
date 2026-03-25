'use client';

import dynamic from 'next/dynamic';
import { Track } from '@/hooks/useTracks';

const CesiumMapInner = dynamic(
  () => import('./CesiumMapInner').then((m) => ({ default: m.CesiumMapInner })),
  {
    ssr: false,
    loading: () => (
      <div
        style={{
          width: '100%',
          height: '100%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          background: 'radial-gradient(ellipse at 50% 50%, #0a0f1a, #060810)',
          fontFamily: "'JetBrains Mono', monospace",
        }}
      >
        <div style={{ fontSize: '9px', letterSpacing: '3px', color: 'rgba(0,255,136,0.4)', textTransform: 'uppercase' }}>
          INITIALIZING CESIUM
        </div>
      </div>
    ),
  }
);

type Props = {
  tracks: Track[];
};

export function CesiumMap({ tracks }: Props) {
  return (
    <div style={{ width: '100%', height: '100%', position: 'relative' }}>
      <CesiumMapInner tracks={tracks} />
    </div>
  );
}
