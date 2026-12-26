# Empire Dominion — Development Plan

> Independent game project based on LibreHold. This is a modified fork, not the original LibreHold service and not endorsed by its authors.

## Project direction

Build an original persistent kingdom strategy game for desktop and mobile, taking inspiration from the broad genre and progression loop of games such as Rise of Kingdoms without copying their protected names, art, maps, characters, UI, audio, or other distinctive expression.

The existing LibreHold codebase is the functional foundation. Preserve its proven server-side simulation and gameplay systems while evolving the presentation and adding features incrementally.

## Non-negotiable repository rules

- Work in the `empire-dominion-dev` branch for this project.
- Do not modify or merge into any VANTAFRONT / IONFALL repository.
- Keep the upstream LibreHold history and notices intact.
- Do not remove AGPL-3.0 or the additional terms in `LICENSING.md`.
- Keep the required author notice and clearly identify this as a modified version based on LibreHold.
- LibreHold artwork is not commercially licensed. Replace it with original or commercially licensed assets before any commercial server, paid access, paid items, or advertising. Do not edit or reuse the restricted artwork outside the permissions in `LICENSE-ART.md`.
- Audit every third-party asset and dependency license before release.

## What the current codebase already provides

Based on the upstream README and development documentation:

- Go authoritative game server with a hexagonal architecture.
- React + TypeScript browser client.
- PostgreSQL persistence and Valkey counters.
- Docker-based local/server deployment.
- Building economy and progression (15 building types documented upstream).
- Multiple troop types (12 documented upstream), recruitment and marching.
- Scouting, support, field battles, reports, loyalty and conquest.
- Market and farming assistant.
- Bots that build, farm and wage war.
- Instant games, private player-hosted worlds and admin-created persistent worlds.
- Browser/mobile responsive interface and map with pinch zoom.
- Client and server test suites.

These are documented capabilities; each must be verified by running the fork and its tests before being treated as release-ready.

## Product target

### Phase 0 — Baseline and reproducibility

1. Install prerequisites from the current upstream guide: Node.js 24+, Go 1.27+, Docker with Compose.
2. Start Postgres and Valkey using the repository's documented development command.
3. Run the account site, game client and Go server locally.
4. Create a test world and verify a complete player loop.
5. Run client tests, server tests, typecheck and production build.
6. Record exact commands, versions, test totals, failures and screenshots.
7. Do not perform broad refactors before the baseline is recorded.

### Phase 1 — Identity and legal-safe visual foundation

1. Establish the original working title **Empire Dominion** (name subject to trademark/domain review).
2. Add original logo, color system, typography and interface design.
3. Replace restricted LibreHold pixel artwork with original or commercially licensed art before commercial use.
4. Maintain a visible, appropriate notice identifying the project as a modified version based on LibreHold and preserve required copyright notices.
5. Create an asset register recording source, author, license, purchase proof (if applicable) and permitted uses.

### Phase 2 — Kingdom presentation

1. Upgrade the settlement presentation from the current 2.5D/pixel-art scene toward a polished isometric/3D-feeling kingdom.
2. Keep gameplay state and authoritative rules on the server; presentation must not invent game outcomes.
3. Show building levels, construction, upgrades, production, damage/state and city progression clearly.
4. Add original building models/sprites, terrain, lighting, effects and UI.
5. Maintain responsive touch controls and acceptable performance on mid-range Android devices.

### Phase 3 — World map and strategic layer

1. Improve world-map readability, terrain variety, territory borders and points of interest.
2. Add clear march routes, army state, travel time, scouting visibility and battle feedback.
3. Evolve territory control and alliance systems only after the existing world/march/conquest rules are understood.
4. Make all strategic outcomes server-authoritative and persist them in PostgreSQL.
5. Add map filters, minimap, event markers and mobile-friendly navigation.

### Phase 4 — Original commanders and civilizations

1. Design original civilizations with distinct visual identity and balanced progression.
2. Add commanders as a new system only after a data model and balance design are reviewed.
3. Keep commander skills and bonuses transparent, testable and server-authoritative.
4. Avoid pay-to-win design; monetization must not sell competitive combat power.

### Phase 5 — Alliances, wars and live operations

1. Audit existing accounts, worlds, invitations and admin functions before expanding them.
2. Design alliances, membership roles, chat/moderation, shared territory and coordinated wars.
3. Add seasonal events and long-term progression with server-side validation.
4. Add observability, backups, restore tests, rate limits, abuse prevention and moderation tools.

### Phase 6 — Release readiness

- Reproducible local development setup.
- Automated client/server tests and CI.
- Production build and deployment guide.
- Database migration and backup/restore verification.
- Android packaging/PWA assessment and Windows packaging assessment; do not claim native support until tested.
- Performance tests with realistic concurrent players and world simulation.
- Security and license review.
- Known-issues list and honest release notes.

## First implementation milestone

The first milestone is **not** a visual overhaul. It is a verified, repeatable local build of this fork:

- Document installed tool versions.
- Confirm database and Valkey startup.
- Confirm account creation/login and admin world creation.
- Confirm a player can enter a world, build, collect resources, recruit/move troops and complete a battle/conquest loop.
- Run and report client tests, server tests, typecheck and production build.
- Fix only blockers and regressions discovered in this baseline.

## Definition of done for each task

A task is complete only when:
- The implementation exists in the repository.
- Relevant tests pass (or a documented reason explains why they cannot run).
- The feature is exercised in the running game when applicable.
- No existing gameplay system is silently removed or replaced with a mock.
- The change is committed to `empire-dominion-dev`.
- The report lists files changed, commit SHA, tests run and remaining limitations.


---

# EMPIRE DOMINION — PRODUCT NORTH STAR

## Non-negotiable target

Empire Dominion is intended to become an original, persistent, mobile-first kingdom strategy game in the same broad genre and with the same core player fantasy as Rise of Kingdoms. It must not stop at being a reskinned village browser game.

The intended experience is:
- A beautiful, zoomable, living 3D kingdom map with terrain, rivers, forests, mountains, roads, settlements, resource nodes, neutral camps, ruins and strategic locations.
- A detailed 3D city view where the player's capital grows visually as buildings are constructed and upgraded.
- Original civilizations with distinctive architecture, units, culture and balanced identity.
- Collectible original commanders with portraits, rarity, skills, levels, talent progression and equipment.
- Real-time armies that visibly leave cities, travel across the world, gather, reinforce allies and engage in server-resolved battles.
- Alliances with membership, roles, chat, diplomacy, shared objectives, territory, rallies and wars.
- Persistent kingdoms with seasons, events, rankings, rewards, migration/realm rules and long-term progression.
- A mobile-first interface with the clarity, responsiveness and production polish expected from a modern strategy game, plus a desktop/web client.

## Product truth

The existing LibreHold fork is a gameplay foundation, not the final product and not a promise that the full target already exists. Preserve the useful server systems (economy, construction, units, marches, battle calculations, bots and persistent worlds) while progressively replacing the experience around them.

The project is not complete until the player can experience the above core loop as real, connected gameplay—not mockups, decorative buttons or screenshots.

## Reference boundaries

Use Rise of Kingdoms only as a genre, product-structure and high-level UX reference. Do not copy its source code, assets, maps, commander identities, names, exact UI layouts, text, sounds, logos or distinctive protected expression. Create original names, world lore, civilization identities, commander designs, architecture and art direction. The game must stand on its own.

## Quality gates

- Every displayed action must work end-to-end and persist correctly.
- The server validates resources, ownership, march orders, combat outcomes, commander skills, alliance permissions and rewards.
- Existing worlds and saves migrate safely.
- Automated tests cover new domain rules and persistence; browser/device tests cover core user journeys.
- No pay-to-win monetization. Paid content may be cosmetic or convenience only if it does not confer competitive power.
- Do not call a system finished until it has working server logic, client UX, persistence, tests and clear error states.

## Implementation priorities

1. Establish reproducible build/test baseline.
2. Deliver the first complete strategic world-map experience and improve the settlement into a visually compelling capital.
3. Add persistent civilization selection and distinct visual architecture.
4. Add commander collection, progression, skills and commander-led marches.
5. Add real-time map movement and gathering/neutral objectives with a strong presentation layer.
6. Add alliances, chat, roles, diplomacy, rallies and alliance territory.
7. Add seasonal kingdom events, wars, rewards and long-term progression.
8. Replace all restricted inherited artwork with original/commercially licensed production art and prepare Android/web/desktop releases.

This is the product target. Scope can be delivered in milestones, but the target must not be quietly reduced to a simple reskin.
