"use client";

import { useState } from "react";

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
            title="Alerts"
            aria-label="Alerts"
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
            <BellIcon />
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
          <div
            className="flex-shrink-0"
            style={{
              padding: "10px 12px 8px",
              borderBottom: "1px solid #2A2A3A",
              userSelect: "none",
            }}
          >
            <span
              style={{
                fontSize: "9px",
                letterSpacing: "1.5px",
                textTransform: "uppercase",
                color: "#6B6B7A",
              }}
            >
              Sensor Sources
            </span>
          </div>

          <div className="flex-1 overflow-y-auto" style={{ padding: "12px 0" }}>
            {[
              { label: "GPS Network", signal: "98%", dot: "#00FF88", active: true },
              { label: "Radar Array", signal: "82%", dot: "#00FF88", active: false },
              { label: "Drone Fleet", signal: "64%", dot: "#FFAA00", active: false },
              { label: "Network Sensors", signal: "91%", dot: "#00FF88", active: false },
              { label: "Thermal Grid", signal: "OFF", dot: "#FF3366", active: false },
            ].map((sensor) => (
              <div
                key={sensor.label}
                role="button"
                tabIndex={0}
                aria-pressed={sensor.active}
                className="flex items-center gap-2 cursor-pointer transition-all duration-150"
                style={{
                  padding: "7px 10px",
                  borderLeft: sensor.active
                    ? "2px solid #00FF88"
                    : "2px solid transparent",
                  borderRadius: "0 2px 2px 0",
                  background: sensor.active ? "#1C1C2A" : "transparent",
                  marginBottom: "2px",
                  boxShadow: sensor.active
                    ? "0 0 8px rgba(0,255,136,0.15)"
                    : "none",
                }}
                onMouseEnter={(e) => {
                  if (!sensor.active)
                    e.currentTarget.style.background = "#1C1C2A";
                }}
                onMouseLeave={(e) => {
                  if (!sensor.active)
                    e.currentTarget.style.background = "transparent";
                }}
                onFocus={(e) =>
                  (e.currentTarget.style.outline =
                    "2px solid rgba(0,255,136,0.5)")
                }
                onBlur={(e) => (e.currentTarget.style.outline = "none")}
              >
                <span
                  aria-hidden="true"
                  style={{
                    width: "7px",
                    height: "7px",
                    borderRadius: "50%",
                    background: sensor.dot,
                    flexShrink: 0,
                  }}
                />
                <span
                  className="flex-1 truncate"
                  style={{
                    fontSize: "11px",
                    color: "#E0E0E0",
                    letterSpacing: "0.3px",
                  }}
                >
                  {sensor.label}
                </span>
                <span
                  style={{
                    fontSize: "10px",
                    color: sensor.active ? "#00FF88" : "#6B6B7A",
                    fontWeight: 500,
                  }}
                >
                  {sensor.signal}
                </span>
              </div>
            ))}

            <div
              style={{
                padding: "0 12px",
                marginTop: "20px",
                userSelect: "none",
              }}
            >
              <div
                style={{
                  fontSize: "9px",
                  letterSpacing: "1.5px",
                  textTransform: "uppercase",
                  color: "#6B6B7A",
                  marginBottom: "8px",
                  paddingBottom: "6px",
                  borderBottom: "1px solid #2A2A3A",
                }}
              >
                Active Filters
              </div>
              <div className="flex flex-wrap gap-1">
                {["REGION: SECTOR-7", "LVL: CRITICAL"].map((filter) => (
                  <span
                    key={filter}
                    role="button"
                    tabIndex={0}
                    aria-label={`Remove filter ${filter}`}
                    className="inline-flex items-center gap-1 cursor-pointer transition-all duration-150"
                    style={{
                      background: "rgba(0,212,255,0.08)",
                      border: "1px solid rgba(0,212,255,0.2)",
                      borderRadius: "2px",
                      padding: "3px 6px",
                      fontSize: "9px",
                      letterSpacing: "0.5px",
                      color: "#00D4FF",
                    }}
                    onMouseEnter={(e) => {
                      e.currentTarget.style.background =
                        "rgba(0,212,255,0.14)";
                      e.currentTarget.style.borderColor =
                        "rgba(0,212,255,0.4)";
                    }}
                    onMouseLeave={(e) => {
                      e.currentTarget.style.background =
                        "rgba(0,212,255,0.08)";
                      e.currentTarget.style.borderColor =
                        "rgba(0,212,255,0.2)";
                    }}
                  >
                    {filter}
                    <span
                      aria-hidden="true"
                      style={{
                        fontSize: "9px",
                        color: "#6B6B7A",
                        lineHeight: 1,
                      }}
                    >
                      &#x2715;
                    </span>
                  </span>
                ))}
              </div>
            </div>

            <div
              style={{
                padding: "0 12px",
                marginTop: "20px",
                userSelect: "none",
              }}
            >
              <div
                style={{
                  fontSize: "9px",
                  letterSpacing: "1.5px",
                  textTransform: "uppercase",
                  color: "#6B6B7A",
                  marginBottom: "8px",
                  paddingBottom: "6px",
                  borderBottom: "1px solid #2A2A3A",
                }}
              >
                Signal Overview
              </div>
              <div className="flex flex-col gap-1.5">
                {[
                  { label: "GPS", pct: 98, color: "#00FF88" },
                  { label: "RADAR", pct: 82, color: "#00FF88" },
                  { label: "DRONE", pct: 64, color: "#FFAA00" },
                  { label: "NET", pct: 91, color: "#00FF88" },
                ].map((s) => (
                  <div key={s.label} className="flex items-center gap-1.5">
                    <span
                      style={{
                        fontSize: "9px",
                        color: "#6B6B7A",
                        width: "42px",
                        letterSpacing: "0.5px",
                        flexShrink: 0,
                      }}
                    >
                      {s.label}
                    </span>
                    <div
                      className="flex-1"
                      style={{
                        height: "4px",
                        background: "#2A2A3A",
                        borderRadius: "1px",
                        overflow: "hidden",
                      }}
                    >
                      <div
                        style={{
                          height: "100%",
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
            style={{
              padding: "10px 12px",
              borderTop: "1px solid #2A2A3A",
              userSelect: "none",
            }}
          >
            <div
              className="flex items-center gap-2"
              style={{
                background: "#1C1C2A",
                border: "1px solid #2A2A3A",
                borderRadius: "2px",
                padding: "8px 10px",
              }}
            >
              <div
                className="flex items-center justify-center flex-shrink-0"
                style={{
                  width: "30px",
                  height: "30px",
                  borderRadius: "2px",
                  background: "rgba(0,255,136,0.12)",
                  border: "1px solid rgba(0,255,136,0.25)",
                  fontSize: "11px",
                  fontWeight: 700,
                  color: "#00FF88",
                }}
              >
                OP
              </div>
              <div className="flex-1 min-w-0">
                <div
                  className="truncate"
                  style={{
                    fontSize: "10px",
                    fontWeight: 700,
                    color: "#E0E0E0",
                    letterSpacing: "0.3px",
                  }}
                >
                  OPERATOR-7
                </div>
                <div
                  style={{
                    fontSize: "9px",
                    color: "#00FF88",
                    letterSpacing: "0.5px",
                    textTransform: "uppercase",
                    marginTop: "1px",
                  }}
                >
                  CLEARANCE L4
                </div>
              </div>
            </div>
          </div>
        </aside>

        {/* === MAP CENTER === */}
        <div
          id="map-center"
          className="flex-1 relative overflow-hidden"
          style={{
            background:
              "radial-gradient(ellipse 60% 50% at 50% 50%, rgba(0,255,136,0.04) 0%, transparent 70%), radial-gradient(ellipse 100% 100% at 50% 50%, #0a0f1a 0%, #060810 100%)",
          }}
        >
          {/* Grid overlay */}
          <div
            aria-hidden="true"
            className="absolute inset-0 pointer-events-none"
            style={{
              backgroundImage:
                "linear-gradient(rgba(0,255,136,0.04) 1px, transparent 1px), linear-gradient(90deg, rgba(0,255,136,0.04) 1px, transparent 1px)",
              backgroundSize: "40px 40px",
              zIndex: 1,
            }}
          />

          {/* Sector lines */}
          <div
            aria-hidden="true"
            className="absolute pointer-events-none"
            style={{
              left: 0,
              right: 0,
              top: "50%",
              height: "1px",
              background: "rgba(0,212,255,0.06)",
              zIndex: 2,
            }}
          />
          <div
            aria-hidden="true"
            className="absolute pointer-events-none"
            style={{
              top: 0,
              bottom: 0,
              left: "50%",
              width: "1px",
              background: "rgba(0,212,255,0.06)",
              zIndex: 2,
            }}
          />

          {/* Range rings */}
          {[200, 350, 500].map((size) => (
            <div
              key={size}
              aria-hidden="true"
              className="absolute pointer-events-none"
              style={{
                width: `${size}px`,
                height: `${size}px`,
                border: "1px solid rgba(0,255,136,0.06)",
                borderRadius: "50%",
                left: "50%",
                top: "50%",
                transform: "translate(-50%, -50%)",
                zIndex: 2,
              }}
            />
          ))}

          {/* Telemetry card */}
          <div
            aria-label="Active track telemetry"
            className="absolute"
            style={{
              top: "14px",
              left: "14px",
              zIndex: 20,
              background: "rgba(18,18,26,0.92)",
              border: "1px solid #2A2A3A",
              borderRadius: "2px",
              padding: "10px 12px",
              minWidth: "200px",
              backdropFilter: "blur(4px)",
              boxShadow: "0 4px 20px rgba(0,0,0,0.5)",
              userSelect: "none",
            }}
          >
            <div
              className="flex items-center gap-1.5"
              style={{
                fontSize: "9px",
                fontWeight: 700,
                color: "#00FF88",
                letterSpacing: "1.2px",
                textTransform: "uppercase",
                marginBottom: "8px",
                paddingBottom: "6px",
                borderBottom: "1px solid #2A2A3A",
              }}
            >
              <span
                aria-hidden="true"
                style={{
                  width: "6px",
                  height: "6px",
                  borderRadius: "50%",
                  background: "#00FF88",
                  flexShrink: 0,
                  animation: "blink 1.5s step-end infinite",
                }}
              />
              LIVE TELEMETRY
            </div>
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "1fr 1fr",
                gap: "6px 12px",
              }}
            >
              {[
                { k: "TRACKS", v: "24", type: "good" },
                { k: "ALERTS", v: "3", type: "" },
                { k: "SECTOR", v: "7-ALPHA", type: "info" },
                { k: "FUSION", v: "94%", type: "good" },
              ].map((f) => (
                <div key={f.k}>
                  <div
                    style={{
                      fontSize: "9px",
                      textTransform: "uppercase",
                      letterSpacing: "0.8px",
                      color: "#6B6B7A",
                      marginBottom: "1px",
                    }}
                  >
                    {f.k}
                  </div>
                  <div
                    style={{
                      fontSize: "11px",
                      color:
                        f.type === "good"
                          ? "#00FF88"
                          : f.type === "info"
                          ? "#00D4FF"
                          : "#E0E0E0",
                    }}
                  >
                    {f.v}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Map controls */}
          <div
            className="absolute flex flex-col gap-1"
            style={{ top: "14px", right: "14px", zIndex: 20 }}
          >
            {[
              { label: "+", aria: "Zoom in" },
              { label: "−", aria: "Zoom out" },
              { label: "⊕", aria: "Reset view" },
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
            className="absolute flex gap-2"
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

          {/* Map placeholder */}
          <div
            className="absolute inset-0 flex items-center justify-center pointer-events-none"
            style={{ zIndex: 3, userSelect: "none" }}
          >
            <div className="text-center">
              <div
                style={{
                  fontSize: "9px",
                  letterSpacing: "3px",
                  textTransform: "uppercase",
                  color: "rgba(0,255,136,0.2)",
                  fontWeight: 700,
                }}
              >
                3D CESIUM MAP
              </div>
              <div
                style={{
                  fontSize: "9px",
                  letterSpacing: "1.5px",
                  textTransform: "uppercase",
                  color: "rgba(107,107,122,0.4)",
                  marginTop: "4px",
                }}
              >
                TASK 17 — PENDING
              </div>
            </div>
          </div>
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
          {/* Panel topbar */}
          <div
            className="flex items-center justify-between flex-shrink-0"
            style={{
              padding: "12px 14px 10px",
              borderBottom: "1px solid #2A2A3A",
              userSelect: "none",
            }}
          >
            <span
              style={{
                fontSize: "11px",
                fontWeight: 700,
                color: "#E0E0E0",
                letterSpacing: "1px",
                textTransform: "uppercase",
              }}
            >
              TRACK ANALYSIS
            </span>
            <span
              className="inline-flex items-center gap-1"
              style={{
                background: "rgba(0,255,136,0.08)",
                border: "1px solid rgba(0,255,136,0.25)",
                borderRadius: "2px",
                padding: "2px 7px",
                fontSize: "9px",
                fontWeight: 700,
                color: "#00FF88",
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
                  background: "#00FF88",
                  animation: "blink 1.5s step-end infinite",
                }}
              />
              ACTIVE
            </span>
          </div>

          {/* Scroll body */}
          <div
            className="flex-1 overflow-y-auto"
            style={{ padding: "12px 14px" }}
          >
            {/* Bento grid */}
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "1fr 1fr",
                gap: "6px",
                marginBottom: "14px",
              }}
            >
              {[
                {
                  k: "ACTIVE TRACKS",
                  v: "24",
                  color: "#00FF88",
                  sub: "+3 since last scan",
                },
                {
                  k: "ALERTS",
                  v: "3",
                  color: "#FF3366",
                  sub: "2 critical",
                },
                {
                  k: "CONFIDENCE",
                  v: "94%",
                  color: "#00D4FF",
                  sub: "Kalman filtered",
                },
                {
                  k: "UPTIME",
                  v: "99%",
                  color: "#E0E0E0",
                  sub: "All systems",
                },
              ].map((card) => (
                <div
                  key={card.k}
                  className="transition-all duration-150 cursor-default"
                  style={{
                    background: "#1C1C2A",
                    border: "1px solid #2A2A3A",
                    borderRadius: "2px",
                    padding: "10px 12px",
                    userSelect: "none",
                  }}
                  onMouseEnter={(e) =>
                    (e.currentTarget.style.borderColor =
                      "rgba(0,255,136,0.2)")
                  }
                  onMouseLeave={(e) =>
                    (e.currentTarget.style.borderColor = "#2A2A3A")
                  }
                >
                  <div
                    style={{
                      fontSize: "9px",
                      letterSpacing: "1.5px",
                      textTransform: "uppercase",
                      color: "#6B6B7A",
                      marginBottom: "6px",
                    }}
                  >
                    {card.k}
                  </div>
                  <div
                    style={{
                      fontSize: "28px",
                      fontWeight: 700,
                      lineHeight: 1,
                      letterSpacing: "-1px",
                      color: card.color,
                    }}
                  >
                    {card.v}
                  </div>
                  <div
                    style={{
                      fontSize: "10px",
                      color: "#6B6B7A",
                      marginTop: "4px",
                    }}
                  >
                    {card.sub}
                  </div>
                </div>
              ))}
            </div>

            {/* Confidence trend */}
            <div style={{ marginBottom: "14px" }}>
              <div
                style={{
                  fontSize: "9px",
                  letterSpacing: "1.5px",
                  textTransform: "uppercase",
                  color: "#6B6B7A",
                  paddingBottom: "6px",
                  borderBottom: "1px solid #2A2A3A",
                  marginBottom: "10px",
                  userSelect: "none",
                }}
              >
                Confidence Trend
              </div>
              <div
                className="flex items-end gap-1"
                style={{
                  height: "64px",
                  background: "#1C1C2A",
                  border: "1px solid #2A2A3A",
                  borderRadius: "2px",
                  padding: "6px 8px 4px",
                }}
              >
                {[72, 78, 80, 85, 82, 88, 90, 91, 89, 94].map((h, i) => (
                  <div
                    key={i}
                    className="flex-1 flex flex-col justify-end h-full"
                  >
                    <div
                      style={{
                        width: "100%",
                        background: "#00FF88",
                        borderRadius: "1px 1px 0 0",
                        height: `${(h / 100) * 48}px`,
                        opacity: i === 9 ? 1 : 0.6,
                        boxShadow:
                          i === 9
                            ? "0 0 6px rgba(0,255,136,0.4)"
                            : "none",
                        minHeight: "4px",
                      }}
                    />
                  </div>
                ))}
              </div>
              <div
                className="flex justify-between"
                style={{ marginTop: "4px", userSelect: "none" }}
              >
                <span style={{ fontSize: "10px", color: "#6B6B7A" }}>
                  -10 scans
                </span>
                <span style={{ fontSize: "10px", color: "#00FF88" }}>
                  94% current
                </span>
              </div>
            </div>

            {/* Incident log */}
            <div style={{ marginBottom: "14px" }}>
              <div
                style={{
                  fontSize: "9px",
                  letterSpacing: "1.5px",
                  textTransform: "uppercase",
                  color: "#6B6B7A",
                  paddingBottom: "6px",
                  borderBottom: "1px solid #2A2A3A",
                  marginBottom: "10px",
                  userSelect: "none",
                }}
              >
                Incident Log
              </div>
              <div className="flex flex-col gap-1">
                {[
                  {
                    title: "DRONE SIGNAL LOST — UNIT 4",
                    meta: "14:32:01 · GPS-7 · SECTOR-7",
                    color: "#FF3366",
                    bg: "rgba(255,51,102,0.07)",
                  },
                  {
                    title: "RADAR ANOMALY DETECTED",
                    meta: "14:31:44 · RAD-2 · BEARING 042",
                    color: "#FFAA00",
                    bg: "rgba(255,170,0,0.07)",
                  },
                  {
                    title: "NEW TRACK ACQUIRED: TRK-091",
                    meta: "14:31:22 · FUSED · CONF 87%",
                    color: "#00D4FF",
                    bg: "rgba(0,212,255,0.06)",
                  },
                  {
                    title: "THERMAL SIGNATURE RESOLVED",
                    meta: "14:30:58 · THM-1 · CLASSIFIED",
                    color: "#00FF88",
                    bg: "rgba(0,255,136,0.06)",
                  },
                ].map((inc) => (
                  <div
                    key={inc.title}
                    role="button"
                    tabIndex={0}
                    className="flex items-start gap-2 cursor-pointer transition-all duration-150"
                    style={{
                      padding: "7px 8px",
                      borderRadius: "2px",
                      borderLeft: `2px solid ${inc.color}`,
                      background: inc.bg,
                    }}
                    onMouseEnter={(e) =>
                      (e.currentTarget.style.filter =
                        "brightness(1.15)")
                    }
                    onMouseLeave={(e) =>
                      (e.currentTarget.style.filter = "brightness(1)")
                    }
                    onFocus={(e) =>
                      (e.currentTarget.style.outline =
                        "2px solid rgba(0,255,136,0.5)")
                    }
                    onBlur={(e) => (e.currentTarget.style.outline = "none")}
                  >
                    <span
                      aria-hidden="true"
                      style={{
                        width: "6px",
                        height: "6px",
                        borderRadius: "50%",
                        background: inc.color,
                        flexShrink: 0,
                        marginTop: "4px",
                      }}
                    />
                    <div className="flex-1 min-w-0">
                      <div
                        className="truncate"
                        style={{
                          fontSize: "11px",
                          fontWeight: 500,
                          color: "#E0E0E0",
                          marginBottom: "2px",
                        }}
                      >
                        {inc.title}
                      </div>
                      <div
                        style={{
                          fontSize: "9px",
                          color: "#6B6B7A",
                          letterSpacing: "0.3px",
                        }}
                      >
                        {inc.meta}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* Action buttons */}
          <div
            className="flex gap-1.5 flex-shrink-0"
            style={{
              padding: "10px 14px",
              borderTop: "1px solid #2A2A3A",
            }}
          >
            <button
              className="flex-1 cursor-pointer transition-all duration-150"
              style={{
                background: "#00FF88",
                color: "#0A0A0F",
                border: "none",
                borderRadius: "2px",
                padding: "10px 16px",
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: "11px",
                fontWeight: 700,
                letterSpacing: "1px",
                textTransform: "uppercase",
                userSelect: "none",
              }}
              onMouseEnter={(e) =>
                (e.currentTarget.style.boxShadow =
                  "0 0 16px rgba(0,255,136,0.45)")
              }
              onMouseLeave={(e) =>
                (e.currentTarget.style.boxShadow = "none")
              }
              onFocus={(e) =>
                (e.currentTarget.style.outline =
                  "2px solid rgba(0,255,136,0.5)")
              }
              onBlur={(e) => (e.currentTarget.style.outline = "none")}
            >
              ACQUIRE TRACK
            </button>
            <button
              className="cursor-pointer transition-all duration-150"
              style={{
                background: "transparent",
                color: "#E0E0E0",
                border: "1px solid #2A2A3A",
                borderRadius: "2px",
                padding: "10px 12px",
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: "13px",
                lineHeight: 1,
                userSelect: "none",
              }}
              aria-label="Export data"
              title="Export"
              onMouseEnter={(e) => {
                e.currentTarget.style.borderColor = "#00FF88";
                e.currentTarget.style.color = "#00FF88";
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.borderColor = "#2A2A3A";
                e.currentTarget.style.color = "#E0E0E0";
              }}
              onFocus={(e) =>
                (e.currentTarget.style.outline =
                  "2px solid rgba(0,255,136,0.5)")
              }
              onBlur={(e) => (e.currentTarget.style.outline = "none")}
            >
              &#x2913;
            </button>
          </div>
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
              onMouseEnter={(e) => (e.currentTarget.style.color = "#E0E0E0")}
              onMouseLeave={(e) => (e.currentTarget.style.color = "#6B6B7A")}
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
            color: "#00FF88",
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
              background: "#00FF88",
              boxShadow: "0 0 6px rgba(0,255,136,0.6)",
            }}
          />
          ALL SYSTEMS OPERATIONAL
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
