'use client';

import { Track } from '@/hooks/useTracks';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  Cell,
} from 'recharts';

type Props = {
  tracks: Track[];
};

const FALLBACK_DATA = [
  { id: 'TRK-01', confidence: 72 },
  { id: 'TRK-02', confidence: 78 },
  { id: 'TRK-03', confidence: 80 },
  { id: 'TRK-04', confidence: 85 },
  { id: 'TRK-05', confidence: 82 },
  { id: 'TRK-06', confidence: 88 },
  { id: 'TRK-07', confidence: 90 },
  { id: 'TRK-08', confidence: 94 },
];

export function ConfidenceChart({ tracks }: Props) {
  const data =
    tracks.length > 0
      ? tracks
          .slice(-8)
          .map((t) => ({
            id: t.id.slice(-5),
            confidence: Math.round(t.confidence * 100),
          }))
      : FALLBACK_DATA;

  const latest = data[data.length - 1]?.confidence ?? 0;

  return (
    <div style={{ marginBottom: '14px' }}>
      <div
        style={{
          fontSize: '9px',
          letterSpacing: '1.5px',
          textTransform: 'uppercase',
          color: '#6B6B7A',
          paddingBottom: '6px',
          borderBottom: '1px solid #2A2A3A',
          marginBottom: '10px',
          userSelect: 'none',
        }}
      >
        Confidence Trend
      </div>
      <div
        style={{
          height: '72px',
          background: '#1C1C2A',
          border: '1px solid #2A2A3A',
          borderRadius: '2px',
          padding: '6px 4px 4px',
        }}
      >
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data} margin={{ top: 0, right: 2, left: -28, bottom: 0 }}>
            <XAxis
              dataKey="id"
              tick={{ fill: '#6B6B7A', fontSize: 8, fontFamily: 'JetBrains Mono, monospace' }}
              axisLine={false}
              tickLine={false}
            />
            <YAxis
              domain={[0, 100]}
              tick={{ fill: '#6B6B7A', fontSize: 8, fontFamily: 'JetBrains Mono, monospace' }}
              axisLine={false}
              tickLine={false}
              tickCount={3}
            />
            <Tooltip
              cursor={false}
              contentStyle={{
                background: '#1C1C2A',
                border: '1px solid #2A2A3A',
                borderRadius: '2px',
                fontFamily: 'JetBrains Mono, monospace',
                fontSize: '10px',
                color: '#E0E0E0',
              }}
              formatter={(value) => [`${value ?? '--'}%`, 'Confidence']}
            />
            <Bar dataKey="confidence" radius={[1, 1, 0, 0]}>
              {data.map((entry, i) => (
                <Cell
                  key={entry.id}
                  fill="#00FF88"
                  opacity={i === data.length - 1 ? 1 : 0.55}
                />
              ))}
            </Bar>
          </BarChart>
        </ResponsiveContainer>
      </div>
      <div
        className="flex justify-between"
        style={{ marginTop: '4px', userSelect: 'none' }}
      >
        <span style={{ fontSize: '10px', color: '#6B6B7A' }}>-8 tracks</span>
        <span style={{ fontSize: '10px', color: '#00FF88' }}>
          {latest > 0 ? `${latest}% current` : '--'}
        </span>
      </div>
    </div>
  );
}
