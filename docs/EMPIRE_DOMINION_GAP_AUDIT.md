# Empire Dominion — Source-Based Gameplay Gap Audit

**Repository:** `jonilokoxon-beep/librehold`  
**Branch:** `empire-dominion-dev`  
**Last updated:** 2026-12-22. Sections 1 and 2 reflect the code and tests; see the progress file for each test run.

## 1. What the inherited game already provides

The current codebase is not an empty framework. It already contains a substantial server-authoritative settlement strategy game.

| System | Evidence in repository | Assessment |
|---|---|---|
| City / settlement construction | `server/internal/game/data_buildings.go`, `buildings.go`, `village.go`; client `VillageView.tsx`, `BuildingsTable.tsx` | Existing, preserve and reskin |
| Economy | Wood, clay, iron; production, storage, population, resource accrual | Existing, rebalance only after design |
| Buildings | 15 building IDs, including main hall, barracks, stable, workshop, academy, smithy, market, farms, storage and wall | Existing foundation |
| Troops | 12 unit IDs, with infantry, cavalry, archers, scouts and siege units | Existing foundation |
| Recruitment / research | Building queues, research queues, server rules and client screens | Existing foundation |
| Marches and orders | Attack, support, return, trade and intercept commands | Existing, server-authoritative |
| Combat | Battle resolution, field encounters, reports, losses and conquest rules | Existing, preserve before extending |
| World map | Generated terrain, villages, army layers, minimap, zoom/pan, map-region loading | Existing, needs a stronger strategic presentation |
| Multiplayer worlds | Persistent admin worlds, instant games and private player-hosted worlds | Existing, but world lifecycle and scale need product decisions |
| Bots | Economy, expansion, attacks, defence, farming and adaptation | Existing, preserve |
| Quests / reports / ranking | Existing game state, screens and server use cases | Existing, can become progression and live-ops foundation |

## 2. State of the new systems

| System | Works today | Missing |
|---|---|---|
| Civilizations | choice on joining, one trait each, kept in the database | own architecture, special units, changing it |
| Commanders | 3 commanders, recruitment, levels, 4 skills each, one leads attacks | fragments, stars, talents, secondary commander, portraits, defence |
| Alliances | create, invite, accept, leave, kick, officers, transfer leadership, chat with delete and mute, construction help | territory with bonuses (allies are only marked on the map), shared help, rallies, technology, wars, rankings |
| Capital and world map | the inherited village view and map | new capital view, fog, resource nodes, alliance territory |
| Armies and combat | the inherited troops, marches, battles and reports | formations, two commanders, field battles led by commanders |
| Inventory and equipment | 7 items forged and equipped on commanders, effects in battle | drops, materials, consumables, rarity and upgrades, item art |
| Store and premium currency | test mode only: free crowns, two offers, history | real catalogue, balance review |
| VIP and season pass | test mode: eight tiers, two tracks, three VIP levels | balance, timed seasons |
| Offers | nothing | all of it |
| Real payments | nothing | needs an authorised provider, its credentials and replaced artwork |
| Events and live operations | inherited quests and world news | event framework, rewards, admin tools for them |
| Tutorial for the new systems | a first-steps list | guided walkthrough |
| Original commercial art | name and emblem | in-game art is still under `LICENSE-ART.md` (non-commercial, no paid items) |

## 3. Important product distinction

The inherited game is primarily a tile-based settlement growth and conquest strategy game. It already has a useful persistent-world simulation and server-authoritative rules, but it is not yet a full kingdom-builder with commanders, civilizations and alliances.

We should keep its proven economy, city construction, marches, battle calculations, bots and world persistence while building the missing social and progression layers around them.

## 4. Recommended implementation order

### Milestone A — Foundation and verification
- Restore and verify the local build on the user's machine or a CI runner.
- Keep the server as the authority for all progression, combat, resource and alliance state.
- Add contract tests before changing the player state and world persistence.

### Milestone B — Original civilization identity
- Define 3 original, balanced civilizations with distinct visual architecture and cultural motifs.
- Store a player's civilization in persistent player state.
- Apply only small, transparent, non-pay-to-win starting/economic traits.
- Make the selection immutable per world initially, or define a server-validated migration/change cost before allowing changes.

### Milestone C — Commander MVP
- Add original commander records, rarity tiers, XP/levels, skills and progression.
- Persist owned commanders and progression in the existing per-player state only after validating snapshot/replay compatibility.
- Assign commanders to marches; validate ownership and loadout on the server.
- Add commander bonuses to combat only through explicit, tested server formulas.
- Provide original placeholder portraits only until commercial-safe artwork is ready.

### Milestone D — Alliances MVP
- Add alliance identity, membership, roles and invitations.
- Add server-authoritative alliance membership and permissions.
- Add alliance chat with moderation/rate limits.
- Add shared reinforcement and a first alliance objective.
- Add alliance data migrations and transactional concurrency tests.

### Milestone E — World and territorial warfare
- Introduce alliance structures and territory control on the existing world map.
- Add resource locations and objectives designed for group play.
- Add alliance war scoring, battle logs, seasons and rewards.

### Milestone F — Art and launch
- Replace restricted inherited art with original or commercially licensed assets.
- Redesign city, map, commander, alliance and battle screens as one coherent visual language.
- Run build, unit, integration, load, security and browser tests.
- Verify backups, migrations, moderation, privacy and release/licensing obligations.

## 5. Engineering constraints

- Keep all work on `empire-dominion-dev`; do not merge to `main`.
- Keep the original server as authority. Never trust client-submitted resources, troops, commander ownership, combat results or alliance permissions.
- Preserve action logs, replay determinism and world transactions when introducing new state.
- Any new persistent fields need backward-compatible defaults for existing worlds and explicit tests for old saves.
- Do not add UI controls for systems that have no working server-backed behavior.
- Do not claim the game is Rise-of-Kingdoms-equivalent until the missing systems above are implemented and verified.
- Preserve AGPL-3.0 notices and comply with the separate artwork licence.

## 6. Next block

A guided tutorial.
Offers: a one-time starter pack and a first-purchase bonus exist in the test store; no timed or rotating offers.
Events: three rotate and are counted server-side; no alliance or ranked events and no admin scheduling yet.
