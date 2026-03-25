'use client';

import { Track } from '@/hooks/useTracks';

type Props = {
  tracks: Track[];
};

export function BentoStats({ tracks }: Props) {
  const count = tracks.length;
  const avgConfidence =
    count > 0
      ? tracks.reduce((sum, t) => sum + t.confidence, 0) / count
      : 0;

  const cards = [
    {
      k: 'FUSION SCORE',
      v: count > 0 ? `${Math.round(avgConfidence * 100)}%` : '--',
      color: '#00FF88',
      sub: 'Kalman filtered',
    },
    {
      k: 'ACTIVE TRACKS',
      v: count > 0 ? String(count) : '--',
      color: '#00D4FF',
      sub: 'live fused tracks',
    },
    {
      k: 'FALSE POS.',
      v: '0.02%',
      color: '#E0E0E0',
      sub: 'below threshold',
    },
    {
      k: 'KALMAN \u0394',
      v: '14ms',
      color: '#E0E0E0',
      sub: 'filter latency',
    },
  ];

  return (
    <div
      style={{
        display: 'grid',
        gridTemplateColumns: '1fr 1fr',
        gap: '6px',
        marginBottom: '14px',
      }}
    >
      {cards.map((card) => (
        <div
          key={card.k}
          className="transition-all duration-150 cursor-default"
          style={{
            background: '#1C1C2A',
            border: '1px solid #2A2A3A',
            borderRadius: '2px',
            padding: '10px 12px',
            userSelect: 'none',
          }}
          onMouseEnter={(e) =>
            (e.currentTarget.style.borderColor = 'rgba(0,255,136,0.2)')
          }
          onMouseLeave={(e) => (e.currentTarget.style.borderColor = '#2A2A3A')}
        >
          <div
            style={{
              fontSize: '9px',
              letterSpacing: '1.5px',
              textTransform: 'uppercase',
              color: '#6B6B7A',
              marginBottom: '6px',
            }}
          >
            {card.k}
          </div>
          <div
            style={{
              fontSize: '28px',
              fontWeight: 700,
              lineHeight: 1,
              letterSpacing: '-1px',
              color: card.color,
            }}
          >
            {card.v}
          </div>
          <div style={{ fontSize: '10px', color: '#6B6B7A', marginTop: '4px' }}>
            {card.sub}
          </div>
        </div>
      ))}
    </div>
  );
}
