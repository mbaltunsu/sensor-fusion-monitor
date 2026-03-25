'use client';

import { useEffect, useRef, useState } from 'react';
import { Track } from '@/hooks/useTracks';
import { TelemetryOverlay } from './TelemetryOverlay';

// Use global Cesium from CDN loaded in layout.tsx
declare const Cesium: typeof import('cesium');

function classColor(classification: string): string {
  const c = classification.toLowerCase();
  if (c.includes('drone')) return '#FFAA00';
  if (c.includes('aircraft') || c.includes('air')) return '#00D4FF';
  return '#00FF88';
}

function pointSize(classification: string): number {
  if (classification === 'aircraft') return 14;
  if (classification === 'drone') return 12;
  return 10;
}

const MAX_TRAIL_POINTS = 20;

type TrailPoint = { lat: number; lon: number; alt: number };

type HoveredTrack = { track: Track; x: number; y: number };

const SENSOR_STATIONS = [
  { id: 'radar-station', label: 'RADAR STATION', lat: 34.052, lon: -118.244, type: 'radar', rangekm: 200 },
  { id: 'net-node-1', label: 'NET NODE ALPHA', lat: 34.0522, lon: -118.2437, type: 'network', rangekm: 10 },
  { id: 'net-node-2', label: 'NET NODE BRAVO', lat: 34.0195, lon: -118.4912, type: 'network', rangekm: 10 },
  { id: 'net-node-3', label: 'NET NODE CHARLIE', lat: 34.1478, lon: -118.1445, type: 'network', rangekm: 10 },
  { id: 'net-node-4', label: 'NET NODE DELTA', lat: 33.9425, lon: -118.4081, type: 'network', rangekm: 10 },
] as const;

type Props = {
  tracks: Track[];
};

export function CesiumMapInner({ tracks }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const viewerRef = useRef<InstanceType<typeof Cesium.Viewer> | null>(null);
  const entitiesRef = useRef<Map<string, InstanceType<typeof Cesium.Entity>>>(new Map());
  const trailEntitiesRef = useRef<Map<string, InstanceType<typeof Cesium.Entity>>>(new Map());
  const trailsRef = useRef<Map<string, TrailPoint[]>>(new Map());
  const [selectedTrack, setSelectedTrack] = useState<Track | null>(null);
  const [hoveredTrack, setHoveredTrack] = useState<HoveredTrack | null>(null);
  const [ready, setReady] = useState(false);

  // Wait for Cesium CDN to load
  useEffect(() => {
    if (typeof Cesium !== 'undefined') {
      setReady(true);
      return;
    }
    const interval = setInterval(() => {
      if (typeof Cesium !== 'undefined') {
        setReady(true);
        clearInterval(interval);
      }
    }, 200);
    return () => clearInterval(interval);
  }, []);

  // Initialize viewer
  useEffect(() => {
    if (!ready || !containerRef.current || viewerRef.current) return;

    const viewer = new Cesium.Viewer(containerRef.current, {
      timeline: false,
      animation: false,
      fullscreenButton: false,
      navigationHelpButton: false,
      baseLayerPicker: false,
      geocoder: false,
      homeButton: false,
      sceneModePicker: false,
      selectionIndicator: false,
      infoBox: false,
    });

    // Dark styling
    viewer.scene.backgroundColor = Cesium.Color.fromCssColorString('#0A0A0F');
    if (viewer.scene.skyBox) viewer.scene.skyBox.show = false;
    if (viewer.scene.sun) viewer.scene.sun.show = false;
    if (viewer.scene.moon) viewer.scene.moon.show = false;
    if (viewer.scene.skyAtmosphere) viewer.scene.skyAtmosphere.show = false;
    viewer.scene.globe.enableLighting = false;
    viewer.scene.globe.baseColor = Cesium.Color.fromCssColorString('#0E1420');

    // Improvement 3: Grid overlay on globe surface
    try {
      viewer.scene.globe.material = Cesium.Material.fromType('Grid', {
        color: new Cesium.Color(0, 1, 0.53, 0.08),
        cellAlpha: 0.0,
        lineCount: new Cesium.Cartesian2(36, 18),
        lineThickness: new Cesium.Cartesian2(1.0, 1.0),
        lineOffset: new Cesium.Cartesian2(0.0, 0.0),
      });
    } catch {
      // CDN version may not support globe material — silently skip
    }

    // Fly to LA at 200km altitude
    viewer.camera.flyTo({
      destination: Cesium.Cartesian3.fromDegrees(-118.0, 34.1, 200000),
      orientation: {
        heading: Cesium.Math.toRadians(0),
        pitch: Cesium.Math.toRadians(-75),
        roll: 0,
      },
      duration: 0,
    });

    // Improvement 2: Static sensor station markers + range circles
    for (const station of SENSOR_STATIONS) {
      const isRadar = station.type === 'radar';
      const rangeColor = isRadar
        ? Cesium.Color.fromCssColorString('#00D4FF')
        : Cesium.Color.fromCssColorString('#00FF88');
      const fillAlpha = isRadar ? 0.06 : 0.04;
      const outlineAlpha = 0.2;

      // Marker square (billboard using a canvas-drawn square)
      viewer.entities.add({
        position: Cesium.Cartesian3.fromDegrees(station.lon, station.lat, 0),
        point: {
          pixelSize: 8,
          color: Cesium.Color.fromCssColorString('#6B6B7A'),
          outlineColor: Cesium.Color.fromCssColorString('#2A2A3A'),
          outlineWidth: 1,
          disableDepthTestDistance: Number.POSITIVE_INFINITY,
        },
        label: {
          text: station.label,
          font: '8px JetBrains Mono, monospace',
          fillColor: Cesium.Color.fromCssColorString('#6B6B7A'),
          outlineColor: Cesium.Color.fromCssColorString('#0A0A0F'),
          outlineWidth: 2,
          style: Cesium.LabelStyle.FILL_AND_OUTLINE,
          pixelOffset: new Cesium.Cartesian2(0, 14),
          disableDepthTestDistance: Number.POSITIVE_INFINITY,
          showBackground: false,
        },
      });

      // Range circle
      viewer.entities.add({
        position: Cesium.Cartesian3.fromDegrees(station.lon, station.lat, 0),
        ellipse: {
          semiMajorAxis: station.rangekm * 1000,
          semiMinorAxis: station.rangekm * 1000,
          material: rangeColor.withAlpha(fillAlpha),
          outline: true,
          outlineColor: rangeColor.withAlpha(outlineAlpha),
          outlineWidth: 1,
          height: 0,
        },
      });
    }

    // Click handler
    const handler = new Cesium.ScreenSpaceEventHandler(viewer.scene.canvas);
    handler.setInputAction((movement: any) => {
      const picked = viewer.scene.pick(movement.position);
      if (Cesium.defined(picked) && picked.id && picked.id._trackData) {
        setSelectedTrack(picked.id._trackData as Track);
      } else {
        setSelectedTrack(null);
      }
    }, Cesium.ScreenSpaceEventType.LEFT_CLICK);

    // Improvement 1: Hover tooltip handler
    handler.setInputAction((movement: any) => {
      const picked = viewer.scene.pick(movement.endPosition);
      if (Cesium.defined(picked) && picked.id && picked.id._trackData) {
        setHoveredTrack({
          track: picked.id._trackData as Track,
          x: movement.endPosition.x,
          y: movement.endPosition.y,
        });
      } else {
        setHoveredTrack(null);
      }
    }, Cesium.ScreenSpaceEventType.MOUSE_MOVE);

    viewerRef.current = viewer;

    return () => {
      handler.destroy();
      viewer.destroy();
      viewerRef.current = null;
      entitiesRef.current.clear();
      trailEntitiesRef.current.clear();
      trailsRef.current.clear();
    };
  }, [ready]);

  // Update track entities
  useEffect(() => {
    const viewer = viewerRef.current;
    if (!viewer) return;

    const currentIds = new Set(tracks.map((t) => t.id));
    const existing = entitiesRef.current;
    const trailExisting = trailEntitiesRef.current;

    // Remove stale entities
    for (const [id, entity] of existing) {
      if (!currentIds.has(id)) {
        viewer.entities.remove(entity);
        existing.delete(id);
      }
    }
    for (const [id, entity] of trailExisting) {
      if (!currentIds.has(id)) {
        viewer.entities.remove(entity);
        trailExisting.delete(id);
        trailsRef.current.delete(id);
      }
    }

    // Add or update entities
    for (const track of tracks) {
      const pos = Cesium.Cartesian3.fromDegrees(
        track.fused_lon,
        track.fused_lat,
        track.fused_altitude
      );
      const color = Cesium.Color.fromCssColorString(classColor(track.classification));
      const labelText = `${track.label || track.id}\n${Math.round(track.confidence * 100)}%`;

      // Append position to trail history
      const history = trailsRef.current.get(track.id) ?? [];
      history.push({ lat: track.fused_lat, lon: track.fused_lon, alt: track.fused_altitude });
      if (history.length > MAX_TRAIL_POINTS) history.shift();
      trailsRef.current.set(track.id, history);

      let entity = existing.get(track.id);
      if (entity) {
        entity.position = pos as any;
        if (entity.label) {
          (entity.label.text as any) = labelText;
        }
        if (entity.point) {
          (entity.point.color as any) = color;
          (entity.point.pixelSize as any) = pointSize(track.classification);
        }
        (entity as any)._trackData = track;
      } else {
        entity = viewer.entities.add({
          position: pos,
          point: {
            pixelSize: pointSize(track.classification),
            color,
            outlineColor: Cesium.Color.fromCssColorString('#0A0A0F'),
            outlineWidth: 1,
            disableDepthTestDistance: Number.POSITIVE_INFINITY,
          },
          label: {
            text: labelText,
            font: '10px JetBrains Mono, monospace',
            fillColor: Cesium.Color.fromCssColorString('#E0E0E0'),
            outlineColor: Cesium.Color.fromCssColorString('#0A0A0F'),
            outlineWidth: 2,
            style: Cesium.LabelStyle.FILL_AND_OUTLINE,
            pixelOffset: new Cesium.Cartesian2(0, -18),
            disableDepthTestDistance: Number.POSITIVE_INFINITY,
            showBackground: true,
            backgroundColor: Cesium.Color.fromCssColorString('#12121A').withAlpha(0.8),
            backgroundPadding: new Cesium.Cartesian2(4, 2),
          },
        });
        (entity as any)._trackData = track;
        existing.set(track.id, entity);
      }

      // Render trail polyline when we have at least 2 points
      if (history.length >= 2) {
        const positions = Cesium.Cartesian3.fromDegreesArrayHeights(
          history.flatMap((p) => [p.lon, p.lat, p.alt])
        );

        const trailEntity = trailExisting.get(track.id);
        if (trailEntity) {
          viewer.entities.remove(trailEntity);
        }

        const newTrail = viewer.entities.add({
          polyline: {
            positions,
            width: 2,
            material: new Cesium.PolylineGlowMaterialProperty({
              glowPower: 0.2,
              color,
            }),
          },
        });
        trailExisting.set(track.id, newTrail);
      }
    }
  }, [tracks]);

  if (!ready) {
    return (
      <div
        style={{
          width: '100%',
          height: '100%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          background: 'radial-gradient(ellipse at 50% 50%, #0a0f1a, #060810)',
          fontFamily: "'JetBrains Mono', monospace",
        }}
      >
        <div style={{ fontSize: '9px', letterSpacing: '3px', color: 'rgba(0,255,136,0.4)', textTransform: 'uppercase' }}>
          LOADING CESIUM...
        </div>
      </div>
    );
  }

  return (
    <div style={{ position: 'relative', width: '100%', height: '100%' }}>
      <div ref={containerRef} style={{ width: '100%', height: '100%' }} />

      {/* Improvement 3 fallback: CSS grid overlay in case globe material is unsupported */}
      <div
        aria-hidden="true"
        style={{
          position: 'absolute',
          inset: 0,
          pointerEvents: 'none',
          backgroundImage:
            'linear-gradient(rgba(0,255,136,0.04) 1px, transparent 1px), linear-gradient(90deg, rgba(0,255,136,0.04) 1px, transparent 1px)',
          backgroundSize: '50px 50px',
          zIndex: 1,
        }}
      />

      {selectedTrack && (
        <TelemetryOverlay track={selectedTrack} onClose={() => setSelectedTrack(null)} />
      )}

      {/* Improvement 1: Hover tooltip */}
      {hoveredTrack && (
        <div
          aria-hidden="true"
          style={{
            position: 'fixed',
            left: hoveredTrack.x + 15,
            top: hoveredTrack.y + 15,
            background: '#12121Aee',
            border: '1px solid #2A2A3A',
            borderRadius: '2px',
            padding: '8px 10px',
            fontFamily: "'JetBrains Mono', monospace",
            fontSize: '10px',
            color: '#E0E0E0',
            pointerEvents: 'none',
            zIndex: 1000,
            minWidth: '160px',
            userSelect: 'none',
          }}
        >
          {/* Label + classification */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '6px', marginBottom: '6px' }}>
            <span style={{ color: '#00FF88', fontWeight: 700, fontSize: '11px' }}>
              {hoveredTrack.track.label || hoveredTrack.track.id}
            </span>
            <span
              style={{
                background: 'rgba(0,212,255,0.12)',
                border: '1px solid rgba(0,212,255,0.25)',
                borderRadius: '2px',
                padding: '1px 4px',
                fontSize: '8px',
                color: '#00D4FF',
                letterSpacing: '0.5px',
                textTransform: 'uppercase',
              }}
            >
              {hoveredTrack.track.classification}
            </span>
          </div>

          {/* Data rows */}
          <div style={{ display: 'grid', gridTemplateColumns: 'auto 1fr', gap: '2px 8px' }}>
            <span style={{ color: '#6B6B7A' }}>COORD</span>
            <span>
              {Math.abs(hoveredTrack.track.fused_lat).toFixed(4)}°{hoveredTrack.track.fused_lat >= 0 ? 'N' : 'S'}{' '}
              {Math.abs(hoveredTrack.track.fused_lon).toFixed(4)}°{hoveredTrack.track.fused_lon >= 0 ? 'E' : 'W'}
            </span>

            <span style={{ color: '#6B6B7A' }}>ALT</span>
            <span>{Math.round(hoveredTrack.track.fused_altitude)}m</span>

            <span style={{ color: '#6B6B7A' }}>SPD</span>
            <span>{Math.round(hoveredTrack.track.speed)} m/s</span>

            <span style={{ color: '#6B6B7A' }}>HDG</span>
            <span>{String(Math.round(hoveredTrack.track.heading)).padStart(3, '0')}°</span>

            <span style={{ color: '#6B6B7A' }}>CONF</span>
            <span style={{ color: '#00FF88' }}>{Math.round(hoveredTrack.track.confidence * 100)}%</span>
          </div>

          {/* Sources */}
          {hoveredTrack.track.sources.length > 0 && (
            <div style={{ marginTop: '6px', paddingTop: '5px', borderTop: '1px solid #2A2A3A' }}>
              <span style={{ color: '#6B6B7A', fontSize: '9px' }}>SRC </span>
              <span style={{ color: '#00D4FF', fontSize: '9px' }}>
                {hoveredTrack.track.sources.join(' + ')}
              </span>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
