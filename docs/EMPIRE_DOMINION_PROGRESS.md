# Empire Dominion — Progress Log

## Current milestone: repository baseline and identity

**Branch:** `empire-dominion-dev`  
**Repository:** `jonilokoxon-beep/librehold`  
**Status:** In progress — initial branding, kingdom UI pass, and source-based gameplay gap audit.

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

### Automated validation checkpoint

- Opened draft PR #1 against this fork's `main` solely as a CI validation checkpoint: https://github.com/jonilokoxon-beep/librehold/pull/1.
- The PR is explicitly marked **do not merge**; `main` has not been modified.
- At the time of this update, GitHub had not exposed any workflow run or check result for the PR. The workflow definition is present in the repository, but automated validation is still unconfirmed.

### Product direction locked

The project target is explicitly the full persistent kingdom-strategy experience described in `docs/EMPIRE_DOMINION_PRODUCT_VISION.md`. The intent is not a simple reskin or a reduced village-management game. The reference is the genre and high-level player experience of Rise of Kingdoms, while all names, lore, art, map design, commanders, UI expression and assets must be original.

### Next work

1. Get a real client/server build and test result from CI or a local checkout.
2. Map the current client screens and data flow to the intended kingdom-game experience.
3. Implement persistent civilization identity as the first new server-backed progression feature, with backward-compatible defaults and tests.
4. Follow with commander progression and then alliances; do not add decorative controls before their server-backed behavior exists.
5. Continue original art replacement before any commercial release.


## Product decision — premium progression

The product direction was updated at the user's request: the game may use a transparent pay-to-win/free-to-play model rather than cosmetics-only monetization. Added `docs/EMPIRE_DOMINION_MONETIZATION.md` to define premium currencies, direct fixed-content offers, VIP, season pass, server-authoritative entitlements, payment integrity and release gates. This is a specification only: no real payment provider, merchant credentials, live checkout or paid entitlement has been implemented. Existing core product vision now references this monetization direction. The next implementation work remains gameplay-first: world/capital presentation, civilizations, commanders and alliances; payment integration must not be faked.


## First gameplay-domain implementation — civilizations

Implemented the first server-side civilization foundation on `empire-dominion-dev`:
- Added three original civilization identities: Aurelian Dominion, Verdant Concord and Ironclad Pact.
- Added a stable civilization ID to the persisted player entity.
- New human players receive Aurelian Dominion as the safe default.
- Added a resolver that safely handles older saves with no civilization field or an unknown value.
- Added Go tests for catalogue completeness/unique IDs and legacy-save fallback.

Important scope boundary: this is the persisted identity/catalogue foundation only. It does not yet provide civilization selection in the join UI, unique building models, unit rosters, or civilization gameplay bonuses. No bonus is advertised as active before its server-side effect and balance tests exist. The Go test suite and full build have not been run in this remote-edit session.


## Second gameplay vertical slice — player civilization selection

Implemented a complete join-time selection path on `empire-dominion-dev`:
- The lobby now offers the three original civilization choices when joining an open world.
- The client sends the selected stable civilization ID with the join request.
- The HTTP handler accepts the optional field; older clients that omit it retain the Aurelian default.
- The application service validates the ID against the server-owned catalogue before joining.
- The game domain has a dedicated `JoinHumanWithCivilization` entry point; the original `JoinHuman` remains backward-compatible and defaults to Aurelian.
- Added app tests for persistence of a selected civilization and rejection of unknown IDs.

Scope boundary: civilization selection is now persisted, but the catalogue's doctrines are descriptive only. No resource, combat, construction, training, or research bonuses are active yet. The existing village scene also does not yet render civilization-specific architecture. The tests were added but have not been executed in this remote-edit session; no build or runtime verification is claimed.


## Third gameplay vertical slice — commander foundation and march leadership

Implemented on `empire-dominion-dev`:
- Added an original server-owned commander catalogue: Aurelius Vane, Lyra Fen and Darius Korr, each with original role, rarity, description and four named skills.
- New human players receive Aurelius Vane at level 1. The roster, active commander, XP, skill points and skill levels are stored in persistent `HumanState`.
- Added server-side operations to change the active commander, award authoritative XP, level up, earn skill points and upgrade skills with validation and caps.
- Completed non-scout battles now award commander XP from server-calculated defender losses and battle outcome; per-battle XP is capped.
- Attack and support marches now carry the active commander ID. A requested commander is rejected unless the player owns it and it exists in the server catalogue.
- Added tests for starter roster, automatic march assignment, XP/level progression, skill-point spending and rejection of unowned commanders.

Current boundary: commander skills do not yet modify battle calculations. Commander selection/progression UI and unlocking additional commanders are pending. The battle XP reward is active, but balance effects from commander skills are not advertised as active. Tests and builds have not been executed in this remote-edit session.


## Fourth gameplay vertical slice — commander doctrines affect real combat

Implemented on `empire-dominion-dev`:
- The first commander doctrine now changes the server's village-battle calculation: skill slot 1 grants +2% attack power per level (maximum +10%).
- The second doctrine reduces losses on victorious attack marches by 1% per level (maximum 5%).
- Modifiers are derived from the commander's persisted server-side skill levels at battle resolution; clients cannot submit these values.
- Existing battles with no upgraded commander skills retain the original formula. Defeated attack marches are not granted a partial-survival exception, preserving the current loss rules.
- Added bounds in the combat resolver so malformed modifiers cannot exceed the intended caps.

Scope boundary: these two effects are shared starter doctrine mechanics, not yet unique per commander. Skill slots 3–4, defensive commander leadership, field-battle integration, commander UI and unlocking additional commanders remain pending. Tests were added in source but have not been executed; no build or runtime verification is claimed.


## Fifth gameplay vertical slice — commander hall and player controls

Implemented on `empire-dominion-dev`:
- Added authenticated, world-scoped server orders to set the active commander and upgrade one of the four skill slots.
- The server validates ownership, available skill points, skill index and skill-level cap through the game-domain rules.
- Exposed the player's persisted commander roster and active commander to the client game state, with backward-compatible optional client fields for older saved states.
- Added a dedicated Commanders navigation view with the owned roster, active assignment, level/XP/skill points, skill descriptions and upgrade controls.
- The UI only enables upgrades when a skill point is available and a skill is below level 5.
- Lyra Fen and Darius Korr are shown as future roster entries, clearly marked as not recruited; they cannot be selected or upgraded.
- English and Polish game catalogues include the new navigation and commander text.

Known limitations: only Aurelius is currently owned by new players; additional commander recruitment/unlock gameplay, portrait artwork, unique skills 3–4 and defensive/field-battle doctrine effects remain future work. Automated tests/build have not been executed in this environment.

## Alliance gameplay slice — server authority and player interface

Implemented the first persistent alliance system on `empire-dominion-dev`:
- Added world-persisted alliance identity, unique name/tag validation, leader/officer/member roles, invitations, acceptance, leaving, member removal, and officer promotion/demotion.
- The server validates every action, limits alliances to 30 members and pending invitations to 10 per player, protects the leader role, and prevents officers from removing other officers.
- Leaders can transfer leadership to another member; a leader who leaves the world automatically hands leadership to the longest-serving remaining member. Invitations are cleaned up if an alliance is disbanded.
- Membership snapshots are synchronized inside the same world transaction, and affected players are notified so their clients can refresh.
- Added seven server order endpoints and lifecycle tests covering creation, invitation, acceptance, role assignment, leadership transfer, leaving, disband and world departure.
- Added client state mapping, typed alliance models, server-backed actions, a responsive Alliance Hall screen, and English/Polish labels. Reused existing pixel icon assets for the mobile navigation tabs.

Implementation boundary:
- This is the membership and invitation foundation. Territory ownership, alliance chat, diplomacy, shared resource donations, rallies, alliance technology, seasonal wars and territorial scoring are not implemented yet.
- Alliance records are mirrored in member HumanState records and synchronized transactionally. This bounded first implementation keeps the existing world persistence model; it should be migrated to a normalized world-level alliance aggregate before very large alliance counts or cross-world alliance networks.
- No build, Go tests, TypeScript typecheck, browser test or CI result has been confirmed in this remote-edit session. The new lifecycle test is committed but not executed.


## Verification checkpoint — 2026-12-22

This replaces the "not yet run" notes above.

Found and fixed (commit `789241d`): the server did not compile (`joinAs` callers), incoming attacks exposed the
attacker's commander, the join log lost the civilization choice, and eight client tests failed.

| Check | Result |
|---|---|
| `npm run format:check`, `typecheck`, `build:web` | pass |
| `npm test` | 812 of 812 pass |
| `go vet` (command, app, game, HTTP API) | pass |
| `go test` for game, app, memory, httpapi, security, web, archtest, cmd | pass |
| `go test` for the Postgres and Valkey adapters, `make e2e` | **not run**: module hosts blocked in that environment |

Manual run against PostgreSQL 16 (the project targets 18) and Redis (it targets Valkey): two registered players
joined with different civilizations; one founded an alliance and invited the other, who accepted on a 360 px
screen. Civilization, alliance and active commander were present in the database afterwards.

Still open: civilizations have no gameplay effect or own architecture; only one commander can be owned; two of his
four doctrines do nothing (and can still be upgraded once a point is earned); alliances have no chat, territory or
rallies; there is no inventory, store, VIP, season pass, events or tutorial for the new systems; the in-game art is
still the original project's non-commercial art.

## Civilization traits and commander recruitment — 2026-12-22

- `adcc68b`: each civilization has one small trait (recruiting −5% time, production +5%, or construction −5% time).
- Lyra Fen and Darius Korr can be recruited for a building requirement and resources. All twelve skills now have an
  effect (attack, losses, haul capacity or experience), stated on screen. This replaces the two skills that did nothing.
- Commander refusal messages live in the game catalogue: the account front page has almost no room left in its
  JavaScript budget.

| Check | Result |
|---|---|
| `npm run format:check`, `typecheck`, `build:web` | pass |
| `npm test` | 819 of 819 pass |
| `go test` for game, app, memory, httpapi, security, archtest, gen, cmd | pass |
| Postgres and Valkey adapter tests, `make e2e` | **not run**: they cannot run in this environment |
| Recruitment in a running game | **not run**: covered by rule and component tests only |

The costs, requirements and percentages are first values and have not been balance-tested.

Still open: fragments, stars, talents, equipment, secondary commander, portraits, commanders in defence.

## Armory: inventory and equipment — 2026-12-22

- Seven items in three slots, forged for resources at a required smithy level; equipped per commander; effects apply in
  battle. Server orders `forge-item` and `equip-item`; kept in the per-player record (no migration).
- The haul bonus cap rose from 20% to 30% so that skills plus a banner are not wasted.

| Check | Result |
|---|---|
| `npm run format:check`, `typecheck`, `build:web` | pass |
| `npm test` | 822 of 822 pass |
| `go test` for game, app, memory, httpapi, security, archtest, gen, cmd | pass |
| Postgres and Valkey adapter tests, `make e2e` | **not run**: they cannot run in this environment |
| Running game (PostgreSQL 16, Redis) | recruit, forge, equip, move an item and a refused order: pass; state found in the database |
| 360 px | equipment lists fit; the resource bar overflows by 9 px with five-digit stock and capacity (**open**) |

The running check set the smithy, stable and resources directly in a throwaway database. Item costs and effects are
first values, not balance-tested.

Still open: item drops from battles, materials, consumables (speed-ups, resource packs), rarity and upgrading items,
original item artwork.

## Alliance chat — 2026-12-23

- Members read and write; live push over the existing update channel; delete and timed mute; rate limit; new table
  (`0017_alliance_chat.sql`), erased with its world. Privacy page says what is kept.
- Also fixed: alliance refusals had no message and showed as an unknown error.

| Check | Result |
|---|---|
| `npm run format:check`, `typecheck`, `build:web` | pass |
| `npm test` | 828 of 828 pass |
| `go test` for game, app, memory, httpapi, security, archtest, gen, cmd | pass |
| Postgres adapter contract test, `make e2e` | **not run**: their dependencies cannot be downloaded here |
| Running game on PostgreSQL 16 and Redis, two browsers and an outsider | live delivery, outsider refused, delete, mute, 360 px without overflow: pass |

Still open: a way for players to report a message, a server admin view of chats, shared help, territory, rallies.

## Alliance help — 2026-12-23

| Check | Result |
|---|---|
| `npm run format:check`, `typecheck`, `build:web` | pass |
| `npm test` | 830 of 830 pass |
| `go test` for game, app, memory, httpapi, archtest, gen, cmd | pass |
| Running game, two browsers: ask, help, second help refused, 360 px | pass |
| Postgres adapter contract test, `make e2e` | **not run** |

Still open: help for recruitment, rewards for helping.


## Chat reports — 2026-12-23

A member reports another's message; the server copies it into the admin's existing report list, where the admin can
erase the message (migration `0018_chat_reports.sql`). `npm test` 831 of 831; `go test` for app, memory, httpapi and
archtest pass; checked in a running game on PostgreSQL. Not run: Postgres contract test, `make e2e`.

## Allies on the map — 2026-12-23

Alliance tags are public and allied villages are framed on the map. It is a marker only, not territory with bonuses.
`npm test` 832 of 832, `go test` for app, httpapi and archtest pass, checked in a running game.

## Test store — 2026-12-23

Server-side crowns, two offers, a purchase history; only with `LH_TEST_STORE=true`. No payments of any kind. Selling
anything would need a payment provider, its credentials and replaced artwork (`LICENSE-ART.md`). `npm test` 834 of
834; checked in a running game on PostgreSQL. Not run: Postgres contract test, `make e2e`.

## Season pass, VIP and first steps — 2026-12-24

Season tiers claimed server-side, premium track for test crowns, VIP discount, a first-steps list in Quests. No real
payments. `npm test` 837 of 837. Not checked in a running game; Postgres contract test and `make e2e` not run.


## Events — 2026-12-25

Three rotating events with server-side progress and claims (orders `join-challenge`, `claim-challenge`), shown in
Quests. No new migration. Not run: Postgres contract test, `make e2e`.

## Starter pack and first purchase — 2026-12-25

One-time offer and a first-purchase bonus in the test store. Added `docker-compose.play.yml` and `docs/COMO_PROBAR.md`
to play the branch locally. The image build was not run (Docker Hub unreachable); `docker compose config` passes.

## Guide and deputy commander — 2026-12-25

A next-step guide above the village, and a second commander per army (order `set-deputy-commander`). No migration:
commands are stored as jsonb.

## Deposits — 2026-12-25

Resource gathering from the Map screen (order `gather`). A gathering army is stored as a returning command, so
population, conquest and field battles treat it like any army on its way home. No migration. Deposits are per village,
not contested, and not drawn on the map itself.
