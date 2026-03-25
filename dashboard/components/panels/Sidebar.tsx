'use client';

import { SensorStatus } from '@/hooks/useSensors';

type Props = {
  sensors: SensorStatus[];
};

function signalDot(avgConfidence: number): string {
  if (avgConfidence >= 0.8) return '#00FF88';
  if (avgConfidence >= 0.5) return '#FFAA00';
  return '#FF3366';
}

function signalLabel(avgConfidence: number): string {
  if (avgConfidence <= 0) return 'STANDBY';
  return `${Math.round(avgConfidence * 100)}%`;
}

const SENSOR_DISPLAY: Record<string, string> = {
  gps: 'GPS',
  radar: 'Radar',
  drone: 'Drone',
  network: 'Network',
  thermal: 'Thermal',
};

const FALLBACK_SENSORS = [
  { type: 'GPS', avg_confidence: 0.98, last_seen: '2026-03-25T00:59:00Z' },
  { type: 'Radar', avg_confidence: 0.82, last_seen: '2026-03-25T00:59:00Z' },
  { type: 'Drone', avg_confidence: 0.64, last_seen: '2026-03-25T00:59:00Z' },
  { type: 'Network', avg_confidence: 0.91, last_seen: '2026-03-25T00:59:00Z' },
  { type: 'Thermal', avg_confidence: 0, last_seen: '' },
];


export function Sidebar({ sensors }: Props) {
  const rawSensors = sensors.length > 0 ? sensors : FALLBACK_SENSORS;

  const displaySensors = rawSensors.map((s) => ({
    ...s,
    displayName: SENSOR_DISPLAY[s.type.toLowerCase()] ?? s.type,
  }));

  const signalBars = displaySensors.slice(0, 4).map((s) => ({
    label: s.displayName.slice(0, 5).toUpperCase(),
    pct: Math.round(s.avg_confidence * 100),
    color: signalDot(s.avg_confidence),
  }));

  return (
    <>
      <div
        className="flex-shrink-0"
        style={{
          padding: '10px 12px 8px',
          borderBottom: '1px solid #2A2A3A',
          userSelect: 'none',
        }}
      >
        <span
          style={{
            fontSize: '9px',
            letterSpacing: '1.5px',
            textTransform: 'uppercase',
            color: '#6B6B7A',
          }}
        >
          Sensor Sources
        </span>
      </div>

      <div className="flex-1 overflow-y-auto" style={{ padding: '12px 0' }}>
        {displaySensors.map((sensor) => {
          const dot = signalDot(sensor.avg_confidence);
          const label = signalLabel(sensor.avg_confidence);
          const isActive = sensor.avg_confidence > 0;
          return (
            <div
              key={sensor.type}
              role="button"
              tabIndex={0}
              aria-pressed={isActive}
              className="flex items-center gap-2 cursor-pointer transition-all duration-150"
              style={{
                padding: '7px 10px',
                borderLeft: isActive ? '2px solid #00FF88' : '2px solid transparent',
                borderRadius: '0 2px 2px 0',
                background: isActive ? '#1C1C2A' : 'transparent',
                marginBottom: '2px',
                boxShadow: isActive ? '0 0 8px rgba(0,255,136,0.15)' : 'none',
              }}
              onMouseEnter={(e) => {
                if (!isActive) e.currentTarget.style.background = '#1C1C2A';
              }}
              onMouseLeave={(e) => {
                if (!isActive) e.currentTarget.style.background = 'transparent';
              }}
              onFocus={(e) =>
                (e.currentTarget.style.outline = '2px solid rgba(0,255,136,0.5)')
              }
              onBlur={(e) => (e.currentTarget.style.outline = 'none')}
            >
              <span
                aria-hidden="true"
                style={{
                  width: '7px',
                  height: '7px',
                  borderRadius: '50%',
                  background: dot,
                  flexShrink: 0,
                }}
              />
              <span
                className="flex-1 truncate"
                style={{ fontSize: '11px', color: '#E0E0E0', letterSpacing: '0.3px' }}
              >
                {sensor.displayName}
              </span>
              <span
                style={{
                  fontSize: '10px',
                  color: isActive ? '#00FF88' : '#6B6B7A',
                  fontWeight: 500,
                }}
              >
                {label}
              </span>
            </div>
          );
        })}

        {/* Active Filters */}
        <div style={{ padding: '0 12px', marginTop: '20px', userSelect: 'none' }}>
          <div
            style={{
              fontSize: '9px',
              letterSpacing: '1.5px',
              textTransform: 'uppercase',
              color: '#6B6B7A',
              marginBottom: '8px',
              paddingBottom: '6px',
              borderBottom: '1px solid #2A2A3A',
            }}
          >
            Active Filters
          </div>
          <div className="flex flex-wrap gap-1">
            {['REGION: SECTOR-7', 'LVL: CRITICAL'].map((filter) => (
              <span
                key={filter}
                role="button"
                tabIndex={0}
                aria-label={`Remove filter ${filter}`}
                className="inline-flex items-center gap-1 cursor-pointer transition-all duration-150"
                style={{
                  background: 'rgba(0,212,255,0.08)',
                  border: '1px solid rgba(0,212,255,0.2)',
                  borderRadius: '2px',
                  padding: '3px 6px',
                  fontSize: '9px',
                  letterSpacing: '0.5px',
                  color: '#00D4FF',
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.background = 'rgba(0,212,255,0.14)';
                  e.currentTarget.style.borderColor = 'rgba(0,212,255,0.4)';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.background = 'rgba(0,212,255,0.08)';
                  e.currentTarget.style.borderColor = 'rgba(0,212,255,0.2)';
                }}
              >
                {filter}
                <span aria-hidden="true" style={{ fontSize: '9px', color: '#6B6B7A', lineHeight: 1 }}>
                  &#x2715;
                </span>
              </span>
            ))}
          </div>
        </div>

        {/* Signal Overview */}
        <div style={{ padding: '0 12px', marginTop: '20px', userSelect: 'none' }}>
          <div
            style={{
              fontSize: '9px',
              letterSpacing: '1.5px',
              textTransform: 'uppercase',
              color: '#6B6B7A',
              marginBottom: '8px',
              paddingBottom: '6px',
              borderBottom: '1px solid #2A2A3A',
            }}
          >
            Signal Overview
          </div>
          <div className="flex flex-col gap-1.5">
            {signalBars.map((s) => (
              <div key={s.label} className="flex items-center gap-1.5">
                <span
                  style={{
                    fontSize: '9px',
                    color: '#6B6B7A',
                    width: '42px',
                    letterSpacing: '0.5px',
                    flexShrink: 0,
                  }}
                >
                  {s.label}
                </span>
                <div
                  className="flex-1"
                  style={{
                    height: '4px',
                    background: '#2A2A3A',
                    borderRadius: '1px',
                    overflow: 'hidden',
                  }}
                >
                  <div
                    style={{
                      height: '100%',
                      width: `${s.pct}%`,
                      background: s.color,
                      boxShadow: `0 0 4px ${s.color}66`,
                    }}
                  />
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Operator card */}
      <div
        className="flex-shrink-0"
        style={{ padding: '10px 12px', borderTop: '1px solid #2A2A3A', userSelect: 'none' }}
      >
        <div
          className="flex items-center gap-2"
          style={{
            background: '#1C1C2A',
            border: '1px solid #2A2A3A',
            borderRadius: '2px',
            padding: '8px 10px',
          }}
        >
          <div
            className="flex items-center justify-center flex-shrink-0"
            style={{
              width: '30px',
              height: '30px',
              borderRadius: '2px',
              background: 'rgba(0,255,136,0.12)',
              border: '1px solid rgba(0,255,136,0.25)',
              fontSize: '11px',
              fontWeight: 700,
              color: '#00FF88',
            }}
          >
            OP
          </div>
          <div className="flex-1 min-w-0">
            <div
              className="truncate"
              style={{ fontSize: '10px', fontWeight: 700, color: '#E0E0E0', letterSpacing: '0.3px' }}
            >
              OPS COMMANDER
            </div>
            <div
              style={{
                fontSize: '9px',
                color: '#00FF88',
                letterSpacing: '0.5px',
                textTransform: 'uppercase',
                marginTop: '1px',
              }}
            >
              LEVEL 4
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
