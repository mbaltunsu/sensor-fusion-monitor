'use client';

import { Track } from '@/hooks/useTracks';
import { Alert } from '@/hooks/useAlerts';
import { ScenarioStatus } from '@/hooks/useScenario';
import { BentoStats } from './BentoStats';
import { ConfidenceChart } from './ConfidenceChart';
import { IncidentLog } from './IncidentLog';
import { ScenarioPanel } from './ScenarioPanel';

type ScenarioControls = {
  status: ScenarioStatus | null;
  loading: boolean;
  start: () => void;
  stop: () => void;
  restart: () => void;
};

type Props = {
  tracks: Track[];
  alerts: Alert[];
  scenarioControls: ScenarioControls;
};

export function RightPanel({ tracks, alerts, scenarioControls }: Props) {
  return (
    <>
      {/* Panel topbar */}
      <div
        className="flex items-center justify-between flex-shrink-0"
        style={{
          padding: '12px 14px 10px',
          borderBottom: '1px solid #2A2A3A',
          userSelect: 'none',
        }}
      >
        <span
          style={{
            fontSize: '11px',
            fontWeight: 700,
            color: '#E0E0E0',
            letterSpacing: '1px',
            textTransform: 'uppercase',
          }}
        >
          TRACK ANALYSIS
        </span>
        <span
          className="inline-flex items-center gap-1"
          style={{
            background: 'rgba(0,255,136,0.08)',
            border: '1px solid rgba(0,255,136,0.25)',
            borderRadius: '2px',
            padding: '2px 7px',
            fontSize: '9px',
            fontWeight: 700,
            color: '#00FF88',
            letterSpacing: '0.8px',
            textTransform: 'uppercase',
          }}
        >
          <span
            aria-hidden="true"
            style={{
              width: '5px',
              height: '5px',
              borderRadius: '50%',
              background: '#00FF88',
              animation: 'blink 1.5s step-end infinite',
            }}
          />
          ACTIVE
        </span>
      </div>

      {/* Scroll body */}
      <div className="flex-1 overflow-y-auto" style={{ padding: '12px 14px' }}>
        <ScenarioPanel tracks={tracks} scenarioControls={scenarioControls} />
        <BentoStats tracks={tracks} />
        <ConfidenceChart tracks={tracks} />
        <IncidentLog alerts={alerts} />
      </div>

      {/* Action buttons */}
      <div
        className="flex gap-1.5 flex-shrink-0"
        style={{ padding: '10px 14px', borderTop: '1px solid #2A2A3A' }}
      >
        <button
          className="flex-1 cursor-pointer transition-all duration-150"
          style={{
            background: '#00FF88',
            color: '#0A0A0F',
            border: 'none',
            borderRadius: '2px',
            padding: '10px 16px',
            fontFamily: "'JetBrains Mono', monospace",
            fontSize: '11px',
            fontWeight: 700,
            letterSpacing: '1px',
            textTransform: 'uppercase',
            userSelect: 'none',
          }}
          onMouseEnter={(e) =>
            (e.currentTarget.style.boxShadow = '0 0 16px rgba(0,255,136,0.45)')
          }
          onMouseLeave={(e) => (e.currentTarget.style.boxShadow = 'none')}
          onFocus={(e) =>
            (e.currentTarget.style.outline = '2px solid rgba(0,255,136,0.5)')
          }
          onBlur={(e) => (e.currentTarget.style.outline = 'none')}
        >
          ACQUIRE TRACK
        </button>
        <button
          className="cursor-pointer transition-all duration-150"
          style={{
            background: 'transparent',
            color: '#E0E0E0',
            border: '1px solid #2A2A3A',
            borderRadius: '2px',
            padding: '10px 12px',
            fontFamily: "'JetBrains Mono', monospace",
            fontSize: '13px',
            lineHeight: 1,
            userSelect: 'none',
          }}
          aria-label="Export data"
          title="Export"
          onMouseEnter={(e) => {
            e.currentTarget.style.borderColor = '#00FF88';
            e.currentTarget.style.color = '#00FF88';
          }}
          onMouseLeave={(e) => {
            e.currentTarget.style.borderColor = '#2A2A3A';
            e.currentTarget.style.color = '#E0E0E0';
          }}
          onFocus={(e) =>
            (e.currentTarget.style.outline = '2px solid rgba(0,255,136,0.5)')
          }
          onBlur={(e) => (e.currentTarget.style.outline = 'none')}
        >
          &#x2913;
        </button>
      </div>
    </>
  );
}
