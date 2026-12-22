# Empire Dominion — Progress Log

## Current milestone: repository baseline and identity

**Branch:** `empire-dominion-dev`  
**Repository:** `jonilokoxon-beep/librehold`  
**Status:** In progress — initial branding, visual foundation and first kingdom-scene presentation pass.

### Confirmed from repository source

- Client: React 19 + TypeScript + Vite.
- Server: Go, with game rules owned by the server.
- Persistence: PostgreSQL; Valkey is used for shared counters/limits.
- Local development requires Node.js 24+, Go 1.27+ and Docker according to the repository guide.
- Existing game systems documented by the project include settlement construction, resource production, 12 troop types, recruitment, army marches, scouting, support, field battles, reports, loyalty/conquest, bots, and a world map.
- Existing client/server test commands are documented as `npm test` and `npm run server:test`; typecheck/build commands are `npm run typecheck` and `npm run build`.

These are source/documentation findings, not proof that the current fork has been launched or tested in this environment.

### Changes made

- Added the first original CSS-only visual foundation in `src/ui/empireTheme.css`: dark forest/stone surfaces, bronze-gold accents, updated panels, controls, tables and mobile navigation. Added a framed, atmospheric kingdom-diorama presentation around the existing settlement scene without changing its gameplay interactions or artwork.
- Activated the new theme on the game shell while preserving the `pixel` class required by 39 legacy skin selectors; Empire overrides are layered on top instead of disabling the existing UI skin.
- Changed the game document title to **Empire Dominion**.
- Changed the in-game application name in English and Polish catalogs to **Empire Dominion**.
- Updated the repository README heading and introduction to identify this as the Empire Dominion development fork, with direct links to its plan and progress log instead of the original public game site.
- Updated the English and Polish page metadata and added a bilingual footer notice identifying this as a modified version based on LibreHold, preserving the original author/source credits.
- Added an explicit project-origin statement and warning about inherited artwork restrictions.
- Kept the existing gameplay code, server rules, database schema, assets and upstream notices unchanged.

### Verification status

Not yet run in this environment:
- `npm ci`
- `npm run format:check`
- `npm run typecheck`
- `npm run build`
- `npm test`
- `npm run server:test`
- Local browser gameplay and end-to-end tests

The repository CI workflow runs for pull requests, but not for ordinary pushes to this development branch. No CI result is claimed here.

### Legal and release gate

The code is AGPL-3.0-only with additional terms in `LICENSING.md`. Preserve the required author notice and clearly identify the project as a modified version based on LibreHold. The inherited artwork described by `LICENSE-ART.md` may only be used unchanged and non-commercially under the stated conditions. Before advertising, paid access, paid items or commercial server operation, replace all restricted artwork with original or properly licensed assets and review every third-party asset/dependency licence.

### Next work

1. Complete the local baseline and record real test/build results.
2. Map the current client screens and data flow to the intended kingdom-game experience.
3. Continue the original visual system and asset replacement plan before replacing inherited artwork.
4. Implement the first small, server-backed gameplay improvement only after its existing rules and tests are understood.
