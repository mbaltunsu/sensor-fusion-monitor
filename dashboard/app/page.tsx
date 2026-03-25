"use client";

import { useState } from "react";
import { useTracks } from "@/hooks/useTracks";
import { useAlerts } from "@/hooks/useAlerts";
import { useSensors } from "@/hooks/useSensors";
import { useWebSocket } from "@/hooks/useWebSocket";
import { useScenario } from "@/hooks/useScenario";
import { Sidebar } from "@/components/panels/Sidebar";
import { RightPanel } from "@/components/panels/RightPanel";
import { CesiumMap } from "@/components/map/CesiumMap";
import { EventTimeline } from "@/components/timeline/EventTimeline";

const NAV_TABS = ["Map", "Analytics", "Sensors", "Alerts", "Reports"] as const;
type NavTab = (typeof NAV_TABS)[number];

function BellIcon() {
  return (
    <svg
      width="15"
      height="15"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
      <path d="M13.73 21a2 2 0 0 1-3.46 0" />
    </svg>
  );
}

function GearIcon() {
  return (
    <svg
      width="15"
      height="15"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="3" />
      <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
    </svg>
  );
}

function SearchIcon() {
  return (
    <svg
      width="12"
      height="12"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.35-4.35" />
    </svg>
  );
}

export default function Page() {
  const [activeTab, setActiveTab] = useState<NavTab>("Map");
  const { tracks } = useTracks();
  const { alerts } = useAlerts();
  const { sensors } = useSensors();
  const { connected } = useWebSocket();
  const { status: scenarioStatus, loading: scenarioLoading, start, stop, restart } = useScenario();

  const criticalCount = alerts.filter((a) => a.severity === "critical").length;

  return (
    <div
      id="app"
      className="flex flex-col h-full overflow-hidden"
      style={{ fontFamily: "'JetBrains Mono', monospace" }}
    >
      {/* ============ NAVBAR — 48px ============ */}
      <header
        id="navbar"
        className="flex items-center justify-between px-4 flex-shrink-0"
        style={{
          height: "48px",
          minHeight: "48px",
          background: "#12121A",
          borderBottom: "1px solid #2A2A3A",
          zIndex: 100,
          userSelect: "none",
        }}
      >
        {/* Left: Brand + Divider + Nav Tabs */}
        <div className="flex items-center gap-6">
          <div
            className="flex items-center gap-2 whitespace-nowrap"
            style={{
              fontSize: "13px",
              fontWeight: 700,
              color: "#00FF88",
              letterSpacing: "1px",
              textTransform: "uppercase",
              textShadow: "0 0 12px rgba(0,255,136,0.4)",
            }}
          >
            <div
              aria-hidden="true"
              style={{
                width: "10px",
                height: "10px",
                background: "#00FF88",
                transform: "rotate(45deg)",
                boxShadow: "0 0 8px rgba(0,255,136,0.6)",
                flexShrink: 0,
              }}
            />
            SENSOR FUSION
          </div>

          <div
            aria-hidden="true"
            style={{ width: "1px", height: "20px", background: "#2A2A3A" }}
          />

          <nav
            className="flex items-center gap-1"
            role="navigation"
            aria-label="Primary navigation"
          >
            {NAV_TABS.map((tab) => {
              const isActive = activeTab === tab;
              return (
                <button
                  key={tab}
                  onClick={() => setActiveTab(tab)}
                  aria-current={isActive ? "page" : undefined}
                  className="cursor-pointer transition-colors duration-150"
                  style={{
                    fontFamily: "'JetBrains Mono', monospace",
                    fontSize: "11px",
                    fontWeight: 400,
                    color: isActive ? "#00FF88" : "#6B6B7A",
                    padding: "14px 10px 12px",
                    borderBottom: isActive
                      ? "2px solid #00FF88"
                      : "2px solid transparent",
                    borderTop: "none",
                    borderLeft: "none",
                    borderRight: "none",
                    background: "transparent",
                    letterSpacing: "0.8px",
                    textTransform: "uppercase",
                    outline: "none",
                  }}
                  onFocus={(e) =>
                    (e.currentTarget.style.outline =
                      "2px solid rgba(0,255,136,0.5)")
                  }
                  onBlur={(e) => (e.currentTarget.style.outline = "none")}
                  onMouseEnter={(e) => {
                    if (!isActive) e.currentTarget.style.color = "#E0E0E0";
                  }}
                  onMouseLeave={(e) => {
                    if (!isActive) e.currentTarget.style.color = "#6B6B7A";
                  }}
                >
                  {tab}
                </button>
              );
            })}
          </nav>
        </div>

        {/* Right */}
        <div className="flex items-center gap-2">
          {/* WS status indicator */}
          <div
            title={connected ? "WebSocket connected" : "WebSocket disconnected"}
            style={{
              display: "flex",
              alignItems: "center",
              gap: "4px",
              fontSize: "9px",
              color: connected ? "#00FF88" : "#FF3366",
              letterSpacing: "0.8px",
              textTransform: "uppercase",
            }}
          >
            <span
              aria-hidden="true"
              style={{
                width: "5px",
                height: "5px",
                borderRadius: "50%",
                background: connected ? "#00FF88" : "#FF3366",
                boxShadow: connected
                  ? "0 0 5px rgba(0,255,136,0.7)"
                  : "0 0 5px rgba(255,51,102,0.7)",
              }}
            />
            {connected ? "LIVE" : "OFFLINE"}
          </div>

          <div
            style={{
              background: scenarioStatus?.running
                ? 'rgba(0,255,136,0.1)'
                : 'rgba(255,170,0,0.1)',
              border: `1px solid ${scenarioStatus?.running ? 'rgba(0,255,136,0.3)' : 'rgba(255,170,0,0.3)'}`,
              borderRadius: '2px',
              padding: '3px 8px',
              fontSize: '9px',
              fontWeight: 700,
              color: scenarioStatus?.running ? '#00FF88' : '#FFAA00',
              letterSpacing: '1px',
              userSelect: 'none',
            }}
          >
            {scenarioStatus?.running ? 'DEMO ▶' : 'DEMO ■'}
          </div>

          <div className="relative flex items-center">
            <span
              className="absolute left-2 pointer-events-none"
              style={{ color: "#6B6B7A" }}
            >
              <SearchIcon />
            </span>
            <input
              type="text"
              placeholder="Search tracks, sensors..."
              aria-label="Global search"
              className="transition-all duration-150 outline-none"
              style={{
                background: "#0A0A0F",
                border: "1px solid #2A2A3A",
                borderRadius: "2px",
                padding: "5px 10px 5px 26px",
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: "11px",
                color: "#E0E0E0",
                width: "180px",
              }}
              onFocus={(e) => {
                e.currentTarget.style.borderColor = "#00FF88";
                e.currentTarget.style.boxShadow =
                  "0 0 0 2px rgba(0,255,136,0.12)";
              }}
              onBlur={(e) => {
                e.currentTarget.style.borderColor = "#2A2A3A";
                e.currentTarget.style.boxShadow = "none";
              }}
            />
          </div>

          <button
            title={`Alerts${criticalCount > 0 ? ` (${criticalCount} critical)` : ""}`}
            aria-label={`Alerts${criticalCount > 0 ? `, ${criticalCount} critical` : ""}`}
            className="cursor-pointer transition-all duration-150 flex items-center justify-center relative"
            style={{
              width: "32px",
              height: "32px",
              background: "transparent",
              border: "1px solid transparent",
              borderRadius: "2px",
              color: criticalCount > 0 ? "#FF3366" : "#6B6B7A",
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.color = "#E0E0E0";
              e.currentTarget.style.background = "#1C1C2A";
              e.currentTarget.style.borderColor = "#2A2A3A";
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.color =
                criticalCount > 0 ? "#FF3366" : "#6B6B7A";
              e.currentTarget.style.background = "transparent";
              e.currentTarget.style.borderColor = "transparent";
            }}
            onFocus={(e) =>
              (e.currentTarget.style.outline =
                "2px solid rgba(0,255,136,0.5)")
            }
            onBlur={(e) => (e.currentTarget.style.outline = "none")}
          >
            <BellIcon />
            {criticalCount > 0 && (
              <span
                aria-hidden="true"
                style={{
                  position: "absolute",
                  top: "4px",
                  right: "4px",
                  width: "6px",
                  height: "6px",
                  borderRadius: "50%",
                  background: "#FF3366",
                  boxShadow: "0 0 4px rgba(255,51,102,0.8)",
                }}
              />
            )}
          </button>

          <button
            title="Settings"
            aria-label="Settings"
            className="cursor-pointer transition-all duration-150 flex items-center justify-center"
            style={{
              width: "32px",
              height: "32px",
              background: "transparent",
              border: "1px solid transparent",
              borderRadius: "2px",
              color: "#6B6B7A",
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.color = "#E0E0E0";
              e.currentTarget.style.background = "#1C1C2A";
              e.currentTarget.style.borderColor = "#2A2A3A";
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.color = "#6B6B7A";
              e.currentTarget.style.background = "transparent";
              e.currentTarget.style.borderColor = "transparent";
            }}
            onFocus={(e) =>
              (e.currentTarget.style.outline =
                "2px solid rgba(0,255,136,0.5)")
            }
            onBlur={(e) => (e.currentTarget.style.outline = "none")}
          >
            <GearIcon />
          </button>

          <div
            style={{
              background: "rgba(0,255,136,0.08)",
              border: "1px solid rgba(0,255,136,0.3)",
              borderRadius: "2px",
              padding: "4px 8px",
              fontSize: "10px",
              fontWeight: 700,
              color: "#00FF88",
              letterSpacing: "1px",
              whiteSpace: "nowrap",
            }}
          >
            OP-7 // L4
          </div>
        </div>
      </header>

      {/* ============ MAIN AREA ============ */}
      <main id="main" className="flex flex-1 overflow-hidden">
        {/* === LEFT SIDEBAR — 220px === */}
        <aside
          id="sidebar"
          aria-label="Sensor sources"
          className="flex flex-col overflow-hidden flex-shrink-0"
          style={{
            width: "220px",
            minWidth: "220px",
            background: "#12121A",
            borderRight: "1px solid #2A2A3A",
          }}
        >
          <Sidebar sensors={sensors} />
        </aside>

        {/* === MAP CENTER === */}
        <div
          id="map-center"
          className="flex flex-col flex-1 overflow-hidden"
        >
          {/* Map area */}
          <div className="flex-1 relative overflow-hidden">
            <CesiumMap tracks={tracks} />

            {/* Map overlay controls — shown over the Cesium map */}
            <div
              className="absolute flex flex-col gap-1 pointer-events-auto"
              style={{ top: "14px", right: "14px", zIndex: 20 }}
            >
              {[
                { label: "+", aria: "Zoom in" },
                { label: "\u2212", aria: "Zoom out" },
                { label: "\u2295", aria: "Reset view" },
              ].map(({ label, aria }) => (
                <button
                  key={label}
                  aria-label={aria}
                  className="flex items-center justify-center cursor-pointer transition-all duration-150"
                  style={{
                    width: "32px",
                    height: "32px",
                    background: "rgba(18,18,26,0.92)",
                    border: "1px solid #2A2A3A",
                    borderRadius: "2px",
                    color: "#6B6B7A",
                    fontSize: "14px",
                    fontFamily: "'JetBrains Mono', monospace",
                    fontWeight: 700,
                    backdropFilter: "blur(4px)",
                    userSelect: "none",
                  }}
                  onMouseEnter={(e) => {
                    e.currentTarget.style.color = "#00FF88";
                    e.currentTarget.style.borderColor =
                      "rgba(0,255,136,0.35)";
                    e.currentTarget.style.background =
                      "rgba(0,255,136,0.08)";
                  }}
                  onMouseLeave={(e) => {
                    e.currentTarget.style.color = "#6B6B7A";
                    e.currentTarget.style.borderColor = "#2A2A3A";
                    e.currentTarget.style.background =
                      "rgba(18,18,26,0.92)";
                  }}
                  onFocus={(e) =>
                    (e.currentTarget.style.outline =
                      "2px solid rgba(0,255,136,0.5)")
                  }
                  onBlur={(e) => (e.currentTarget.style.outline = "none")}
                >
                  {label}
                </button>
              ))}
            </div>

            {/* Sector badge */}
            <div
              className="absolute flex gap-2 pointer-events-none"
              style={{
                bottom: "14px",
                left: "14px",
                zIndex: 20,
                userSelect: "none",
              }}
            >
              {[
                { k: "SECTOR", v: "7-ALPHA" },
                { k: "MODE", v: "SURVEILLANCE" },
                { k: "TRACKS", v: String(tracks.length) },
              ].map((item) => (
                <div
                  key={item.k}
                  style={{
                    background: "rgba(18,18,26,0.88)",
                    border: "1px solid #2A2A3A",
                    borderLeft: "2px solid #00D4FF",
                    borderRadius: "2px",
                    padding: "5px 8px",
                    backdropFilter: "blur(4px)",
                  }}
                >
                  <div
                    style={{
                      fontSize: "8px",
                      color: "#6B6B7A",
                      textTransform: "uppercase",
                      letterSpacing: "0.8px",
                    }}
                  >
                    {item.k}
                  </div>
                  <div
                    style={{
                      fontSize: "11px",
                      color: "#E0E0E0",
                      fontWeight: 500,
                    }}
                  >
                    {item.v}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Event Timeline */}
          <EventTimeline />
        </div>

        {/* === RIGHT PANEL — 360px === */}
        <aside
          id="right-panel"
          className="flex flex-col overflow-hidden flex-shrink-0"
          style={{
            width: "360px",
            minWidth: "360px",
            background: "#12121A",
            borderLeft: "1px solid #2A2A3A",
          }}
        >
          <RightPanel
            tracks={tracks}
            alerts={alerts}
            scenarioControls={{ status: scenarioStatus, loading: scenarioLoading, start, stop, restart }}
          />
        </aside>
      </main>

      {/* ============ FOOTER — 32px ============ */}
      <footer
        id="footer"
        className="flex items-center justify-between flex-shrink-0"
        style={{
          height: "32px",
          minHeight: "32px",
          background: "#12121A",
          borderTop: "1px solid #2A2A3A",
          padding: "0 16px",
          zIndex: 50,
          userSelect: "none",
        }}
      >
        <span
          style={{
            fontSize: "9px",
            color: "#6B6B7A",
            letterSpacing: "1px",
            textTransform: "uppercase",
          }}
        >
          SENSOR FUSION SYS v2.4.1
        </span>
        <div className="flex gap-4">
          {["DOCS", "API", "SUPPORT"].map((link) => (
            <button
              key={link}
              className="cursor-pointer transition-colors duration-150"
              style={{
                fontSize: "9px",
                color: "#6B6B7A",
                textTransform: "uppercase",
                letterSpacing: "0.8px",
                background: "transparent",
                border: "none",
                fontFamily: "'JetBrains Mono', monospace",
              }}
              onMouseEnter={(e) =>
                (e.currentTarget.style.color = "#E0E0E0")
              }
              onMouseLeave={(e) =>
                (e.currentTarget.style.color = "#6B6B7A")
              }
              onFocus={(e) =>
                (e.currentTarget.style.outline =
                  "2px solid rgba(0,255,136,0.5)")
              }
              onBlur={(e) => (e.currentTarget.style.outline = "none")}
            >
              {link}
            </button>
          ))}
        </div>
        <div
          className="flex items-center gap-1.5"
          style={{
            fontSize: "9px",
            fontWeight: 700,
            color: connected ? "#00FF88" : "#FFAA00",
            letterSpacing: "0.8px",
            textTransform: "uppercase",
          }}
        >
          <span
            aria-hidden="true"
            style={{
              width: "6px",
              height: "6px",
              borderRadius: "50%",
              background: connected ? "#00FF88" : "#FFAA00",
              boxShadow: connected
                ? "0 0 6px rgba(0,255,136,0.6)"
                : "0 0 6px rgba(255,170,0,0.6)",
            }}
          />
          {connected ? "ALL SYSTEMS OPERATIONAL" : "API OFFLINE — DEMO MODE"}
        </div>
      </footer>

      <style>{`
        @keyframes blink {
          0%, 100% { opacity: 1; }
          50% { opacity: 0.2; }
        }
      `}</style>
    </div>
  );
}
