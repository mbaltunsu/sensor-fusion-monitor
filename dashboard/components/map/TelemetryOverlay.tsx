'use client';

import { Track } from '@/hooks/useTracks';

type Props = {
  track: Track;
  onClose: () => void;
};

function formatCoord(val: number, digits = 5) {
  return val.toFixed(digits);
}

function formatTime(iso: string) {
  try {
    return new Date(iso).toLocaleTimeString('en-US', { hour12: false });
  } catch {
    return iso;
  }
}

export function TelemetryOverlay({ track, onClose }: Props) {
  return (
    <div
      role="dialog"
      aria-label={`Telemetry for track ${track.id}`}
      style={{
        position: 'absolute',
        top: '14px',
        left: '14px',
        zIndex: 30,
        background: 'rgba(18,18,26,0.95)',
        border: '1px solid #2A2A3A',
        borderRadius: '2px',
        padding: '10px 12px',
        minWidth: '220px',
        backdropFilter: 'blur(6px)',
        boxShadow: '0 4px 20px rgba(0,0,0,0.6)',
        userSelect: 'none',
        fontFamily: "'JetBrains Mono', monospace",
      }}
    >
      {/* Header */}
      <div
        className="flex items-center justify-between"
        style={{
          fontSize: '9px',
          fontWeight: 700,
          color: '#00FF88',
          letterSpacing: '1.2px',
          textTransform: 'uppercase',
          marginBottom: '8px',
          paddingBottom: '6px',
          borderBottom: '1px solid #2A2A3A',
        }}
      >
        <span style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
          <span
            aria-hidden="true"
            style={{
              width: '6px',
              height: '6px',
              borderRadius: '50%',
              background: '#00FF88',
              flexShrink: 0,
              animation: 'blink 1.5s step-end infinite',
            }}
          />
          TRACK: {track.id}
        </span>
        <button
          onClick={onClose}
          aria-label="Close telemetry panel"
          style={{
            background: 'transparent',
            border: 'none',
            color: '#6B6B7A',
            cursor: 'pointer',
            fontSize: '12px',
            lineHeight: 1,
            padding: '0 2px',
          }}
          onMouseEnter={(e) => (e.currentTarget.style.color = '#E0E0E0')}
          onMouseLeave={(e) => (e.currentTarget.style.color = '#6B6B7A')}
          onFocus={(e) => (e.currentTarget.style.outline = '2px solid rgba(0,255,136,0.5)')}
          onBlur={(e) => (e.currentTarget.style.outline = 'none')}
        >
          &#x2715;
        </button>
      </div>

      {/* Data grid */}
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '1fr 1fr',
          gap: '6px 12px',
        }}
      >
        {[
          { k: 'CLASS', v: track.classification.toUpperCase(), color: '#00D4FF' },
          { k: 'CONF', v: `${Math.round(track.confidence * 100)}%`, color: '#00FF88' },
          { k: 'LAT', v: formatCoord(track.fused_lat), color: '#E0E0E0' },
          { k: 'LON', v: formatCoord(track.fused_lon), color: '#E0E0E0' },
          { k: 'ALT', v: `${Math.round(track.fused_altitude)}m`, color: '#E0E0E0' },
          { k: 'HDG', v: `${Math.round(track.heading)}°`, color: '#E0E0E0' },
          { k: 'SPD', v: `${Math.round(track.speed)} kn`, color: '#E0E0E0' },
          { k: 'SEEN', v: formatTime(track.last_seen), color: '#6B6B7A' },
        ].map(({ k, v, color }) => (
          <div key={k}>
            <div
              style={{
                fontSize: '9px',
                textTransform: 'uppercase',
                letterSpacing: '0.8px',
                color: '#6B6B7A',
                marginBottom: '1px',
              }}
            >
              {k}
            </div>
            <div style={{ fontSize: '11px', color, fontWeight: 500 }}>{v}</div>
          </div>
        ))}
      </div>

      {/* Sources */}
      {track.sources.length > 0 && (
        <div style={{ marginTop: '8px', paddingTop: '6px', borderTop: '1px solid #2A2A3A' }}>
          <div
            style={{
              fontSize: '9px',
              textTransform: 'uppercase',
              letterSpacing: '0.8px',
              color: '#6B6B7A',
              marginBottom: '4px',
            }}
          >
            Sources
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: '3px' }}>
            {track.sources.map((src) => (
              <span
                key={src}
                style={{
                  background: 'rgba(0,212,255,0.08)',
                  border: '1px solid rgba(0,212,255,0.2)',
                  borderRadius: '2px',
                  padding: '2px 5px',
                  fontSize: '9px',
                  color: '#00D4FF',
                  letterSpacing: '0.3px',
                }}
              >
                {src}
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
