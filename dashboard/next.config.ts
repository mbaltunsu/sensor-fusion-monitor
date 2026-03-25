import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  turbopack: {},
  // Cesium static assets are pre-copied to public/cesium via the prebuild script.
  // See scripts/copy-cesium.mjs
};

export default nextConfig;
