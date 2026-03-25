'use client';

import { Alert } from '@/hooks/useAlerts';

type Props = {
  alerts: Alert[];
};

function severityColor(severity: Alert['severity']): { border: string; bg: string; dot: string } {
  switch (severity) {
    case 'critical':
      return { border: '#FF3366', bg: 'rgba(255,51,102,0.07)', dot: '#FF3366' };
    case 'warning':
      return { border: '#FFAA00', bg: 'rgba(255,170,0,0.07)', dot: '#FFAA00' };
    default:
      return { border: '#00D4FF', bg: 'rgba(0,212,255,0.06)', dot: '#00D4FF' };
  }
}

function formatTime(iso: string) {
  try {
    return new Date(iso).toLocaleTimeString('en-US', {
      hour12: false,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  } catch {
    return iso;
  }
}

const FALLBACK_ALERTS: Alert[] = [
  {
    id: '1',
    severity: 'critical',
    message: 'DRONE SIGNAL LOST — UNIT 4',
    timestamp: new Date(Date.now() - 60000).toISOString(),
  },
  {
    id: '2',
    severity: 'warning',
    message: 'RADAR ANOMALY DETECTED',
    timestamp: new Date(Date.now() - 120000).toISOString(),
  },
  {
    id: '3',
    severity: 'info',
    message: 'NEW TRACK ACQUIRED: TRK-091',
    timestamp: new Date(Date.now() - 180000).toISOString(),
  },
  {
    id: '4',
    severity: 'info',
    message: 'THERMAL SIGNATURE RESOLVED',
    timestamp: new Date(Date.now() - 240000).toISOString(),
  },
];

export function IncidentLog({ alerts }: Props) {
  const display = alerts.length > 0 ? alerts : FALLBACK_ALERTS;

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
        Incident Log
      </div>
      <div className="flex flex-col gap-1">
        {display.slice(0, 6).map((inc) => {
          const colors = severityColor(inc.severity);
          return (
            <div
              key={inc.id}
              role="button"
              tabIndex={0}
              className="flex items-start gap-2 cursor-pointer transition-all duration-150"
              style={{
                padding: '7px 8px',
                borderRadius: '2px',
                borderLeft: `2px solid ${colors.border}`,
                background: colors.bg,
              }}
              onMouseEnter={(e) =>
                (e.currentTarget.style.filter = 'brightness(1.15)')
              }
              onMouseLeave={(e) =>
                (e.currentTarget.style.filter = 'brightness(1)')
              }
              onFocus={(e) =>
                (e.currentTarget.style.outline = '2px solid rgba(0,255,136,0.5)')
              }
              onBlur={(e) => (e.currentTarget.style.outline = 'none')}
            >
              <span
                aria-hidden="true"
                style={{
                  width: '6px',
                  height: '6px',
                  borderRadius: '50%',
                  background: colors.dot,
                  flexShrink: 0,
                  marginTop: '4px',
                }}
              />
              <div className="flex-1 min-w-0">
                <div
                  className="truncate"
                  style={{ fontSize: '11px', fontWeight: 500, color: '#E0E0E0', marginBottom: '2px' }}
                >
                  {inc.message}
                </div>
                <div
                  style={{
                    fontSize: '9px',
                    color: '#6B6B7A',
                    letterSpacing: '0.3px',
                    fontFamily: "'JetBrains Mono', monospace",
                  }}
                >
                  {formatTime(inc.timestamp)}
                  {inc.track_id ? ` · ${inc.track_id}` : ''}
                  {` · ${inc.severity.toUpperCase()}`}
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
