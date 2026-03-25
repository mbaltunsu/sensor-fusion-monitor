'use client';

import { Alert } from '@/hooks/useAlerts';

type Props = {
  alerts: Alert[];
};

function severityColor(severity: Alert['severity']) {
  switch (severity) {
    case 'critical':
      return { border: '#FF3366', bg: 'rgba(255,51,102,0.07)', badge: '#FF3366' };
    case 'warning':
      return { border: '#FFAA00', bg: 'rgba(255,170,0,0.07)', badge: '#FFAA00' };
    default:
      return { border: '#00D4FF', bg: 'rgba(0,212,255,0.06)', badge: '#00D4FF' };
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

export function AlertFeed({ alerts }: Props) {
  if (alerts.length === 0) {
    return (
      <div
        style={{
          padding: '12px',
          textAlign: 'center',
          fontSize: '10px',
          color: '#6B6B7A',
          fontFamily: "'JetBrains Mono', monospace",
          userSelect: 'none',
        }}
      >
        NO ACTIVE ALERTS
      </div>
    );
  }

  return (
    <div
      className="overflow-y-auto"
      style={{ maxHeight: '200px' }}
      role="feed"
      aria-label="Alert feed"
    >
      {alerts.map((alert) => {
        const colors = severityColor(alert.severity);
        return (
          <div
            key={alert.id}
            role="article"
            style={{
              display: 'flex',
              alignItems: 'flex-start',
              gap: '8px',
              padding: '6px 10px',
              borderLeft: `2px solid ${colors.border}`,
              borderBottom: '1px solid #1C1C2A',
              background: colors.bg,
              fontFamily: "'JetBrains Mono', monospace",
            }}
          >
            <span
              aria-hidden="true"
              style={{
                width: '6px',
                height: '6px',
                borderRadius: '50%',
                background: colors.badge,
                flexShrink: 0,
                marginTop: '4px',
              }}
            />
            <div style={{ flex: 1, minWidth: 0 }}>
              <div
                style={{
                  fontSize: '11px',
                  color: '#E0E0E0',
                  fontWeight: 500,
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {alert.message}
              </div>
              <div
                style={{ fontSize: '9px', color: '#6B6B7A', marginTop: '1px' }}
              >
                {formatTime(alert.timestamp)}
                {alert.track_id ? ` · ${alert.track_id}` : ''}
              </div>
            </div>
            <span
              style={{
                fontSize: '8px',
                letterSpacing: '0.5px',
                textTransform: 'uppercase',
                color: colors.badge,
                flexShrink: 0,
                marginTop: '2px',
                fontWeight: 700,
              }}
            >
              {alert.severity}
            </span>
          </div>
        );
      })}
    </div>
  );
}
