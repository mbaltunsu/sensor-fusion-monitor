'use client';

import { useEffect, useRef, useState } from 'react';
import { Viewer, Entity, PointGraphics, LabelGraphics } from 'resium';
import * as Cesium from 'cesium';
import { Track } from '@/hooks/useTracks';
import { TelemetryOverlay } from './TelemetryOverlay';

type Props = {
  tracks: Track[];
};

function classColor(classification: string): Cesium.Color {
  const c = classification.toLowerCase();
  if (c.includes('drone')) return Cesium.Color.fromCssColorString('#FFAA00');
  if (c.includes('aircraft') || c.includes('air')) return Cesium.Color.fromCssColorString('#00D4FF');
  return Cesium.Color.fromCssColorString('#00FF88');
}

export function CesiumMapInner({ tracks }: Props) {
  const viewerRef = useRef<Cesium.Viewer | null>(null);
  const [selectedTrack, setSelectedTrack] = useState<Track | null>(null);

  useEffect(() => {
    // Set Cesium base URL before anything renders
    (window as unknown as Record<string, unknown>).CESIUM_BASE_URL = '/cesium';
  }, []);

  return (
    <div style={{ position: 'relative', width: '100%', height: '100%' }}>
      <Viewer
        full
        ref={(v) => {
          if (v?.cesiumElement) {
            viewerRef.current = v.cesiumElement;
            const viewer = v.cesiumElement;

            // Disable default UI elements
            const hide = (el: Element | null | undefined) => {
              if (el && 'style' in el) (el as HTMLElement).style.display = 'none';
            };
            hide(viewer.animation.container);
            hide(viewer.timeline.container);
            hide(viewer.fullscreenButton.container);
            hide(viewer.navigationHelpButton.container);
            hide(viewer.baseLayerPicker.container);
            hide(viewer.geocoder.container);
            hide(viewer.homeButton.container);
            hide(viewer.sceneModePicker.container);

            // Dark background
            viewer.scene.backgroundColor = Cesium.Color.fromCssColorString('#0A0A0F');
            if (viewer.scene.skyBox) viewer.scene.skyBox.show = false;
            if (viewer.scene.sun) viewer.scene.sun.show = false;
            if (viewer.scene.moon) viewer.scene.moon.show = false;
            if (viewer.scene.skyAtmosphere) viewer.scene.skyAtmosphere.show = false;
            viewer.scene.globe.enableLighting = false;
            viewer.scene.globe.baseColor = Cesium.Color.fromCssColorString('#0E1420');

            // Fly to LA area
            viewer.camera.flyTo({
              destination: Cesium.Cartesian3.fromDegrees(-118.24, 34.05, 50000),
              orientation: {
                heading: Cesium.Math.toRadians(0),
                pitch: Cesium.Math.toRadians(-60),
                roll: 0,
              },
              duration: 0,
            });
          }
        }}
        style={{ width: '100%', height: '100%' }}
        timeline={false}
        animation={false}
        fullscreenButton={false}
        navigationHelpButton={false}
        baseLayerPicker={false}
        geocoder={false}
        homeButton={false}
        sceneModePicker={false}
        selectionIndicator={false}
        infoBox={false}
      >
        {tracks.map((track) => (
          <Entity
            key={track.id}
            position={Cesium.Cartesian3.fromDegrees(
              track.fused_lon,
              track.fused_lat,
              track.fused_altitude
            )}
            onClick={() => setSelectedTrack(track)}
          >
            <PointGraphics
              pixelSize={10}
              color={classColor(track.classification)}
              outlineColor={Cesium.Color.fromCssColorString('#0A0A0F')}
              outlineWidth={1}
              disableDepthTestDistance={Number.POSITIVE_INFINITY}
            />
            <LabelGraphics
              text={`${track.id}\n${Math.round(track.confidence * 100)}%`}
              font="10px JetBrains Mono, monospace"
              fillColor={Cesium.Color.fromCssColorString('#E0E0E0')}
              outlineColor={Cesium.Color.fromCssColorString('#0A0A0F')}
              outlineWidth={2}
              style={Cesium.LabelStyle.FILL_AND_OUTLINE}
              pixelOffset={new Cesium.Cartesian2(0, -18)}
              disableDepthTestDistance={Number.POSITIVE_INFINITY}
              showBackground
              backgroundColor={Cesium.Color.fromCssColorString('#12121A').withAlpha(0.8)}
              backgroundPadding={new Cesium.Cartesian2(4, 2)}
            />
          </Entity>
        ))}
      </Viewer>

      {selectedTrack && (
        <TelemetryOverlay
          track={selectedTrack}
          onClose={() => setSelectedTrack(null)}
        />
      )}
    </div>
  );
}
