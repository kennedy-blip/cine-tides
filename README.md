# CINE-TIDES

A cinematic, open-catalog video library built with Vue 3 and plain JavaScript. The project intentionally contains no TypeScript.

## Development

```bash
npm install
npm run dev
```

Create a production web bundle with `npm run build`. The output is `dist/` and is suitable for Vercel static deployment. Capacitor is configured for `com.cinetides.app`.

## Android build

The GitHub Actions workflow installs Node 20 and Java 17, creates the Capacitor Android project, builds the web assets, and assembles a debug-signed APK artifact. The APK is available from the successful workflow run's artifacts; a public APK download is not published until a release workflow has been verified.

## Catalog and media rights

The starter catalog is intentionally small and uses openly identified demo/sample media sources. It is not a commercial streaming catalog and does not provide access to Netflix or other copyrighted services. Users can import their own local video files.

## Implemented foundation

- Vue 3 + Vite SPA with a responsive cinematic home and HTML5 video player.
- HLS.js integration for HLS sources and native playback for supported formats.
- Search, profile switching, rating-based Kids profile filtering, My List, local imports, and watch-progress persistence.
- Cache-backed offline media download/read/delete utilities and app-shell service worker.
- Client-side scene-cut histogram and adaptive rendition selection primitives, with matching optional Rust algorithm modules.
- Go health/recommendation endpoint foundation and deterministic Go curation module.
- Capacitor configuration and CI build workflow.

## Important limitations

The current build is a foundation, not a claim that every feature in the full product brief is complete. Multi-device Watch Party synchronization/signaling, live chat/voice, native Android MediaSession and haptics plugins, automatic intro/recap/credits detection, real adaptive HLS rendition switching, subtitles/audio-track selection, 4K media packaging, bias-light hardware integration, PIN-backed parental controls, and a verified distributable release APK still require implementation and device/network testing. UI controls should not be interpreted as proof of those backend/native capabilities.

## Stack policy

Vue 3.5, ES2024 JavaScript, Rust (optional parity core), Go (API/curation), and Java for future native Android plugins. No `.ts`, `.tsx`, or `tsconfig.json` files are permitted.
