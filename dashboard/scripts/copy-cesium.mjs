/**
 * Copies Cesium static assets from node_modules to public/cesium
 * so the browser can load Workers, Assets, Widgets, and ThirdParty.
 * Run via: node scripts/copy-cesium.mjs
 */
import { cpSync, mkdirSync, existsSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const root = join(__dirname, '..');
const src = join(root, 'node_modules', 'cesium', 'Build', 'Cesium');
const dest = join(root, 'public', 'cesium');

if (!existsSync(src)) {
  console.error('Cesium source not found:', src);
  process.exit(1);
}

for (const dir of ['Workers', 'Assets', 'Widgets', 'ThirdParty']) {
  const from = join(src, dir);
  const to = join(dest, dir);
  if (!existsSync(from)) {
    console.warn(`Cesium ${dir} not found, skipping.`);
    continue;
  }
  mkdirSync(to, { recursive: true });
  cpSync(from, to, { recursive: true });
  console.log(`Copied cesium/${dir} -> public/cesium/${dir}`);
}

console.log('Cesium assets ready.');
