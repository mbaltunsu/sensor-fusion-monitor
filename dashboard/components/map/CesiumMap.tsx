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
          background:
            'radial-gradient(ellipse 60% 50% at 50% 50%, rgba(0,255,136,0.04) 0%, transparent 70%), radial-gradient(ellipse 100% 100% at 50% 50%, #0a0f1a 0%, #060810 100%)',
          fontFamily: "'JetBrains Mono', monospace",
          userSelect: 'none',
        }}
      >
        <div style={{ textAlign: 'center' }}>
          <div
            style={{
              fontSize: '9px',
              letterSpacing: '3px',
              textTransform: 'uppercase',
              color: 'rgba(0,255,136,0.4)',
              fontWeight: 700,
            }}
          >
            INITIALIZING CESIUM
          </div>
          <div
            style={{
              fontSize: '9px',
              letterSpacing: '1.5px',
              textTransform: 'uppercase',
              color: 'rgba(107,107,122,0.5)',
              marginTop: '6px',
            }}
          >
            3D GLOBE LOADING...
          </div>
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
