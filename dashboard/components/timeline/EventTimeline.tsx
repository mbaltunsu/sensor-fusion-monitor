'use client';

import { useEffect, useState } from 'react';

type TimelineEvent = {
  id: string;
  event_type: 'fusion_lock' | 'new_track' | 'track_update' | 'warning' | 'critical';
  message: string;
  timestamp: string;
};

type Props = {
  events?: TimelineEvent[];
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

function tickColor(eventType: TimelineEvent['event_type']): string {
  switch (eventType) {
    case 'critical':
      return '#FF3366';
    case 'warning':
      return '#FFAA00';
    case 'new_track':
      return '#00D4FF';
    case 'fusion_lock':
    case 'track_update':
    default:
      return '#00FF88';
  }
}

function formatTime(iso: string) {
  try {
    const d = new Date(iso);
    const h = String(d.getUTCHours()).padStart(2, '0');
    const m = String(d.getUTCMinutes()).padStart(2, '0');
    const s = String(d.getUTCSeconds()).padStart(2, '0');
    return `${h}:${m}:${s}`;
  } catch {
    return iso;
  }
}

const FALLBACK_EVENTS: TimelineEvent[] = Array.from({ length: 12 }, (_, i) => ({
  id: String(i),
  event_type: (
    ['fusion_lock', 'track_update', 'new_track', 'warning', 'critical'] as const
  )[i % 5],
  message: `Event ${i + 1}`,
  timestamp: `2026-03-25T00:${String(59 - i).padStart(2, '0')}:00.000Z`,
}));

export function EventTimeline({ events: propEvents }: Props) {
  const [fetchedEvents, setFetchedEvents] = useState<TimelineEvent[]>([]);

  useEffect(() => {
    fetch(`${API_URL}/api/events/timeline`)
      .then((r) => r.json())
      .then((data: TimelineEvent[]) => {
        if (Array.isArray(data)) setFetchedEvents(data);
      })
      .catch(() => {});
  }, []);

  const events = propEvents ?? (fetchedEvents.length > 0 ? fetchedEvents : FALLBACK_EVENTS);

  return (
    <div
      style={{
        height: '32px',
        background: '#12121A',
        borderTop: '1px solid #2A2A3A',
        display: 'flex',
        alignItems: 'center',
        paddingLeft: '16px',
        paddingRight: '16px',
        gap: '0',
        flexShrink: 0,
        position: 'relative',
        userSelect: 'none',
      }}
      role="region"
      aria-label="Event timeline"
    >
      {/* Label */}
      <span
        style={{
          fontSize: '8px',
          letterSpacing: '1.2px',
          textTransform: 'uppercase',
          color: '#6B6B7A',
          marginRight: '12px',
          flexShrink: 0,
          whiteSpace: 'nowrap',
        }}
      >
        TIMELINE
      </span>

      {/* Baseline track */}
      <div
        style={{
          flex: 1,
          height: '2px',
          background: '#2A2A3A',
          position: 'relative',
          overflow: 'visible',
        }}
      >
        {/* Ticks */}
        <div
          className="overflow-x-auto"
          style={{
            position: 'absolute',
            inset: 0,
            display: 'flex',
            alignItems: 'center',
            gap: '0',
          }}
        >
          {events.slice(0, 40).map((ev, i) => {
            const color = tickColor(ev.event_type);
            const xPct = ((events.length - 1 - i) / Math.max(events.length - 1, 1)) * 100;
            return (
              <div
                key={ev.id}
                title={`${formatTime(ev.timestamp)} — ${ev.message}`}
                aria-label={`${ev.event_type} at ${formatTime(ev.timestamp)}: ${ev.message}`}
                tabIndex={0}
                style={{
                  position: 'absolute',
                  left: `${xPct}%`,
                  transform: 'translateX(-50%)',
                  width: '3px',
                  height: '10px',
                  background: color,
                  borderRadius: '1px',
                  cursor: 'pointer',
                  boxShadow: `0 0 4px ${color}88`,
                  top: '-4px',
                }}
                onFocus={(e) =>
                  (e.currentTarget.style.outline = '2px solid rgba(0,255,136,0.5)')
                }
                onBlur={(e) => (e.currentTarget.style.outline = 'none')}
              />
            );
          })}
        </div>
      </div>

      {/* Legend */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: '8px',
          marginLeft: '12px',
          flexShrink: 0,
        }}
      >
        {[
          { color: '#00FF88', label: 'FUSE' },
          { color: '#00D4FF', label: 'TRACK' },
          { color: '#FFAA00', label: 'WARN' },
          { color: '#FF3366', label: 'CRIT' },
        ].map(({ color, label }) => (
          <div
            key={label}
            style={{ display: 'flex', alignItems: 'center', gap: '3px' }}
          >
            <span
              aria-hidden="true"
              style={{
                width: '3px',
                height: '8px',
                background: color,
                borderRadius: '1px',
              }}
            />
            <span style={{ fontSize: '8px', color: '#6B6B7A', letterSpacing: '0.5px' }}>
              {label}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}
