import { build } from 'esbuild'
import { copyFile } from 'node:fs/promises'
import pkg from './package.json' with { type: 'json' }
await build({
  entryPoints: ['ui/main.tsx'],
  bundle: true,
  platform: 'browser',
  target: 'chrome110',
  minify: true,
  legalComments: 'eof',
  outfile: 'dist/app.js',
  define: { __APP_VERSION__: JSON.stringify(pkg.version), 'process.env.NODE_ENV': '"production"' },
})
await copyFile('ui/index.html', 'dist/index.html')
