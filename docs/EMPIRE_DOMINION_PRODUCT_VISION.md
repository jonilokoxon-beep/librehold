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
