# Empire Dominion — Source-Based Gameplay Gap Audit

**Repository:** `jonilokoxon-beep/librehold`  
**Branch:** `empire-dominion-dev`  
**Audit type:** Static source inspection. No local launch or automated test run is claimed.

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

## 2. The major Rise-of-Kingdoms-style gaps

The following systems were not found in the inspected player/game model, game screens, or database migration structure. They are product gaps to design and implement, not features to fake in the interface.

1. **Commander roster:** no independent hero/commander entity, rarity, skill tree, level progression, equipment, awakening or commander collection.
2. **Army commanders and formations:** marches currently carry unit counts and orders; they do not carry a selected commander with skills or a formation loadout.
3. **Civilizations / factions:** no player-selected civilization with identity, starting bonuses, architecture set or balanced faction traits.
4. **Alliance system:** no alliance entity, membership/ranks, invitations, alliance chat, shared territory or alliance war lifecycle was found.
5. **Alliance territory:** the map has villages and ownership/conquest, but no alliance-owned structures, flags, territory influence or alliance resource nodes.
6. **Live kingdom events:** quests, news and world events exist, but a seasonal alliance-event framework and kingdom-wide objectives are not present.
7. **Battle presentation:** the existing rules resolve combat and generate reports; a distinct commander-led tactical battle presentation is not yet a demonstrated system.
8. **Original commercial art:** the inherited pixel artwork is subject to separate restrictions in `LICENSE-ART.md`; it is not a safe final commercial art pack.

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

## 6. First concrete feature after this audit

The first substantial new gameplay feature should be **Civilization Identity**, followed by the Commander MVP. Civilization identity is a smaller vertical slice that introduces a player's persistent strategic identity and a controlled, testable bonus before the more complex commander combat system.

This is a source-based design recommendation, not a claim that the feature has been implemented.
