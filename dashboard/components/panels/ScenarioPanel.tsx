'use client';

import { Track } from '@/hooks/useTracks';
import { ScenarioStatus } from '@/hooks/useScenario';

type ScenarioControls = {
  status: ScenarioStatus | null;
  loading: boolean;
  start: () => void;
  stop: () => void;
  restart: () => void;
};

type Props = {
  tracks: Track[];
  scenarioControls: ScenarioControls;
};

const CLASS_COLOR: Record<string, string> = {
  aircraft: '#00D4FF',
  drone: '#FFAA00',
  ground: '#00FF88',
  vehicle: '#00FF88',
  unknown: '#6B6B7A',
};

function classColor(classification: string): string {
  return CLASS_COLOR[classification.toLowerCase()] ?? '#6B6B7A';
}

function narrativeLine(track: Track): string {
  const sensorCount = track.sources?.length ?? 0;
  const sensors = (track.sources ?? []).map((s) => s.toUpperCase()).join(' + ');

  if (track.classification === 'drone') {
    if (sensorCount >= 3) return `MULTI-SENSOR LOCK — ${sensors}`;
    if (sensorCount >= 2) return `Escalating — ${sensors} tracking`;
    return `Initial detection — ${sensors} only`;
  }
  if (track.classification === 'aircraft') {
    return `Patrol active — ${sensors} tracking`;
  }
  // ground / vehicle
  if (track.speed > 0) {
    return `Moving ${Math.round(track.speed * 3.6)} km/h — ${sensors}`;
  }
  return `Stationary — ${sensors}`;
}

function isDroneAlert(track: Track): boolean {
  return track.classification === 'drone' && (track.sources?.length ?? 0) < 3;
}

export function ScenarioPanel({ tracks, scenarioControls }: Props) {
  const labeledTracks = tracks.filter((t) => t.label);

  return (
    <div
      style={{
        background: '#12121A',
        border: '1px solid #2A2A3A',
        borderRadius: '2px',
        marginBottom: '12px',
      }}
    >
      {/* Panel header */}
      <div
        className="flex items-center justify-between"
        style={{
          padding: '9px 12px 8px',
          borderBottom: '1px solid #2A2A3A',
          userSelect: 'none',
        }}
      >
        <div className="flex items-center gap-2">
          {/* Pulsing green dot */}
          <span
            aria-hidden="true"
            style={{
              width: '6px',
              height: '6px',
              borderRadius: '50%',
              background: '#00FF88',
              boxShadow: '0 0 6px rgba(0,255,136,0.7)',
              animation: 'pulse-dot 2s ease-in-out infinite',
              flexShrink: 0,
            }}
          />
          <span
            style={{
              fontSize: '9px',
              fontWeight: 700,
              color: '#6B6B7A',
              letterSpacing: '1.5px',
              textTransform: 'uppercase',
            }}
          >
            ACTIVE SCENARIO
          </span>
        </div>

        {/* TACTICAL DEMO badge */}
        <span
          style={{
            background: 'rgba(0,212,255,0.08)',
            border: '1px solid rgba(0,212,255,0.3)',
            borderRadius: '2px',
            padding: '2px 7px',
            fontSize: '9px',
            fontWeight: 700,
            color: '#00D4FF',
            letterSpacing: '1px',
            textTransform: 'uppercase',
            userSelect: 'none',
          }}
        >
          TACTICAL DEMO
        </span>
      </div>

      {/* Scenario control buttons */}
      <div style={{ padding: '10px 12px 0' }}>
        <div style={{ display: 'flex', gap: '6px', marginBottom: '12px' }}>
          {!scenarioControls.status?.running ? (
            <button
              onClick={scenarioControls.start}
              disabled={scenarioControls.loading}
              style={{
                flex: 1,
                background: '#00FF88',
                color: '#0A0A0F',
                border: 'none',
                borderRadius: '2px',
                padding: '6px 12px',
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: '10px',
                fontWeight: 700,
                letterSpacing: '1px',
                textTransform: 'uppercase',
                cursor: 'pointer',
                transition: 'all 150ms',
                opacity: scenarioControls.loading ? 0.5 : 1,
              }}
            >
              {scenarioControls.loading ? 'STARTING...' : '▶ START SCENARIO'}
            </button>
          ) : (
            <>
              <button
                onClick={scenarioControls.stop}
                disabled={scenarioControls.loading}
                style={{
                  flex: 1,
                  background: 'transparent',
                  color: '#FF3366',
                  border: '1px solid #FF3366',
                  borderRadius: '2px',
                  padding: '6px 8px',
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: '10px',
                  fontWeight: 700,
                  letterSpacing: '1px',
                  textTransform: 'uppercase',
                  cursor: 'pointer',
                  opacity: scenarioControls.loading ? 0.5 : 1,
                }}
              >
                ■ STOP
              </button>
              <button
                onClick={scenarioControls.restart}
                disabled={scenarioControls.loading}
                style={{
                  flex: 1,
                  background: 'transparent',
                  color: '#00D4FF',
                  border: '1px solid #00D4FF',
                  borderRadius: '2px',
                  padding: '6px 8px',
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: '10px',
                  fontWeight: 700,
                  letterSpacing: '1px',
                  textTransform: 'uppercase',
                  cursor: 'pointer',
                  opacity: scenarioControls.loading ? 0.5 : 1,
                }}
              >
                ↻ RESTART
              </button>
            </>
          )}
        </div>

        {scenarioControls.status?.running && (
          <div style={{ fontSize: '9px', color: '#6B6B7A', marginBottom: '8px' }}>
            ELAPSED: {Math.floor((scenarioControls.status.tick_count || 0) / 60)}m{' '}
            {(scenarioControls.status.tick_count || 0) % 60}s
          </div>
        )}
      </div>

      {/* Object list */}
      <div style={{ padding: '8px 0' }}>
        {!scenarioControls.status?.running && labeledTracks.length === 0 ? (
          <div
            style={{
              textAlign: 'center',
              padding: '20px 0',
              color: '#6B6B7A',
              fontSize: '11px',
            }}
          >
            Press START to begin the tactical demonstration
          </div>
        ) : labeledTracks.length === 0 ? (
          <div
            style={{
              padding: '12px',
              fontSize: '10px',
              color: '#6B6B7A',
              textAlign: 'center',
              letterSpacing: '0.8px',
            }}
          >
            AWAITING TRACK DATA...
          </div>
        ) : (
          labeledTracks.map((track, idx) => {
            const color = classColor(track.classification);
            const narrative = narrativeLine(track);
            const alert = isDroneAlert(track);
            const sensorCount = track.sources?.length ?? 0;
            const confidencePct = Math.round(track.confidence * 100);

            return (
              <div
                key={track.id}
                style={{
                  padding: '8px 12px',
                  borderTop: idx === 0 ? 'none' : '1px solid rgba(42,42,58,0.6)',
                }}
              >
                {/* Row 1: color dot + label + classification tag + confidence + sensors */}
                <div className="flex items-center gap-2" style={{ marginBottom: '4px' }}>
                  {/* Color dot */}
                  <span
                    aria-hidden="true"
                    style={{
                      width: '7px',
                      height: '7px',
                      borderRadius: '50%',
                      background: color,
                      boxShadow: `0 0 5px ${color}99`,
                      flexShrink: 0,
                    }}
                  />

                  {/* Object label */}
                  <span
                    style={{
                      fontSize: '11px',
                      fontWeight: 700,
                      color: '#E0E0E0',
                      letterSpacing: '0.5px',
                      userSelect: 'none',
                    }}
                  >
                    {track.label}
                  </span>

                  {/* Classification badge */}
                  <span
                    style={{
                      border: `1px solid ${color}66`,
                      borderRadius: '2px',
                      padding: '1px 5px',
                      fontSize: '9px',
                      fontWeight: 700,
                      color: color,
                      letterSpacing: '1px',
                      textTransform: 'uppercase',
                      userSelect: 'none',
                    }}
                  >
                    {track.classification.toUpperCase()}
                  </span>

                  {/* Spacer */}
                  <div style={{ flex: 1 }} />

                  {/* Confidence */}
                  <span
                    style={{
                      fontSize: '10px',
                      color: confidencePct >= 80 ? '#00FF88' : confidencePct >= 50 ? '#FFAA00' : '#FF3366',
                      fontWeight: 700,
                      letterSpacing: '0.5px',
                      userSelect: 'none',
                    }}
                  >
                    {confidencePct}%
                  </span>

                  {/* Sensor count */}
                  <span
                    style={{
                      fontSize: '9px',
                      color: '#6B6B7A',
                      letterSpacing: '0.8px',
                      textTransform: 'uppercase',
                      userSelect: 'none',
                    }}
                  >
                    {sensorCount} SENSOR{sensorCount !== 1 ? 'S' : ''}
                  </span>
                </div>

                {/* Row 2: speed + narrative */}
                <div
                  className="flex items-center gap-3"
                  style={{ paddingLeft: '15px' }}
                >
                  {/* Speed */}
                  {track.speed > 0 && (
                    <span
                      style={{
                        fontSize: '10px',
                        color: '#6B6B7A',
                        userSelect: 'none',
                      }}
                    >
                      {track.classification === 'aircraft'
                        ? `${Math.round(track.speed)} m/s`
                        : `${Math.round(track.speed * 3.6)} km/h`}
                    </span>
                  )}

                  {/* Narrative */}
                  <span
                    style={{
                      fontSize: '10px',
                      color: alert ? '#FFAA00' : '#6B6B7A',
                      letterSpacing: '0.3px',
                      userSelect: 'none',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                    }}
                  >
                    {narrative}
                  </span>
                </div>
              </div>
            );
          })
        )}
      </div>

      <style>{`
        @keyframes pulse-dot {
          0%, 100% { opacity: 1; box-shadow: 0 0 6px rgba(0,255,136,0.7); }
          50% { opacity: 0.5; box-shadow: 0 0 3px rgba(0,255,136,0.3); }
        }
      `}</style>
    </div>
  );
}
