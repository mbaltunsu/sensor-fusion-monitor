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
      {selectedTrack && (
        <TelemetryOverlay track={selectedTrack} onClose={() => setSelectedTrack(null)} />
      )}
    </div>
  );
}
