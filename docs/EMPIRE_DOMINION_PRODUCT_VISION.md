# EMPIRE DOMINION — PRODUCT NORTH STAR

## Non-negotiable target

Empire Dominion is an original, persistent, mobile-first kingdom strategy game inspired by the broad genre and player fantasy of Rise of Kingdoms. The target is a complete kingdom-builder with a living world, evolving capital, commanders, real-time armies, alliances, conquest, events and long-term progression—not a reskinned village browser game.

## Intended player experience

- A beautiful, zoomable world map with terrain, rivers, forests, mountains, roads, settlements, resource nodes, neutral camps, ruins and strategic locations.
- A detailed capital/city view that visibly evolves as buildings are constructed and upgraded.
- Original civilizations with distinctive architecture, units, culture and strategic identity.
- Collectible original commanders with portraits, rarity, skills, levels, talent progression and equipment.
- Real-time armies that visibly leave cities, travel across the world, gather, reinforce allies and engage in server-resolved battles.
- Alliances with membership, roles, chat, diplomacy, shared objectives, territory, rallies and wars.
- Persistent kingdoms with seasons, events, rankings, rewards, migration/realm rules and long-term progression.
- A polished mobile-first interface, plus desktop/web client.

## Monetization direction — competitive premium progression

The business model may include **pay-to-win mechanics**: paid options can accelerate progression and provide gameplay advantages. This is a deliberate product decision, not a cosmetic-only store. The implementation must nevertheless be transparent, server-authoritative, auditable and balanced so that purchases do not corrupt saves or create exploitable duplication.

Planned monetization systems are specified in `docs/EMPIRE_DOMINION_MONETIZATION.md`:
- Premium currency and a clearly priced store.
- Direct purchases of resource bundles, construction/research/recruitment accelerators and progression packs.
- VIP-style membership with clearly listed daily benefits and convenience bonuses.
- Commander progression materials and equipment progression offers.
- Seasonal passes, limited-time bundles and founder packs.
- Purchase history, receipts, refunds/revocations, fraud checks and entitlement reconciliation.

**Payment integrity rules:** never present a mock purchase as a real payment. Until a real payment provider and platform billing integration are configured and verified, the store must be visibly marked as a development catalogue and must not charge users. No paid random-reward loot boxes are part of the initial design; offers should disclose exact contents, prices and duration. All prices, odds (if ever introduced), renewal terms and gameplay effects must be shown before confirmation.

## Product truth

The existing LibreHold fork is a gameplay foundation, not the final product. Preserve useful server systems (economy, construction, units, marches, battle calculations, bots and persistent worlds) while progressively replacing the experience around them.

The project is not complete until the player can experience the core loop as real, connected gameplay—not mockups, decorative buttons or screenshots.

## Reference boundaries

Use Rise of Kingdoms only as a genre, product-structure and high-level UX reference. Do not copy its source code, assets, maps, commander identities, names, exact UI layouts, text, sounds, logos or distinctive protected expression. Create original names, world lore, civilization identities, commander designs, architecture and art direction.

## Engineering and release gates

- Every displayed action must work end-to-end and persist correctly.
- The server validates resources, ownership, march orders, combat outcomes, commander skills, alliance permissions, purchases and rewards.
- Premium currency and paid entitlements must be granted only after verified provider callbacks/receipt validation; never trust a client-side success flag.
- Purchases must be idempotent and logged, with safe handling for retries, refunds, chargebacks and account recovery.
- Existing worlds and saves migrate safely.
- Automated tests cover new domain rules and persistence; browser/device tests cover core user journeys.
- Do not call a system finished until it has working server logic, client UX, persistence, tests and clear error states.
- Before commercial release, replace inherited restricted artwork with original or properly licensed assets and complete the AGPL/licensing review.

## Implementation priorities

1. Establish reproducible build/test baseline.
2. Deliver the strategic world-map experience and improve the settlement into a visually compelling capital.
3. Implement civilization identity and distinct visual architecture.
4. Implement commander collection, progression, skills and commander-led marches.
5. Add real-time map movement, gathering and neutral objectives with a strong presentation layer.
6. Implement alliances, chat, roles, diplomacy, rallies and alliance territory.
7. Build the server-authoritative premium economy and store, starting with development-only catalogue and entitlement ledger; integrate real billing only after provider setup.
8. Add seasonal kingdom events, wars, rewards and long-term progression.
9. Replace restricted artwork and prepare Android/web/desktop releases.

This is the product target. Scope can be delivered in milestones, but the target must not be quietly reduced to a simple reskin.
