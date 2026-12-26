# EMPIRE DOMINION — MONETIZATION & PREMIUM PROGRESSION SPEC

**Status:** Product specification; not a live store or payment integration.  
**Target branch:** `empire-dominion-dev`

## 1. Business model

Empire Dominion will use a free-to-play model with optional premium purchases. Unlike a cosmetics-only model, paid progression may provide direct gameplay advantages. The player must always see the exact price, contents, effect, limits and expiry before confirming.

## 2. Currency model

| Currency | Earned through | Purchased |
|---|---|---|
| Silver Marks | Daily play, quests, events, combat rewards | No |
| Imperial Gems | Milestones and special events | Yes |
| VIP Merit | VIP progression points from qualifying purchases | No direct sale |

Currency names are original placeholders and can be finalized during UI implementation. Every balance is stored and changed server-side. The client may request an action but never decide the resulting balance.

## 3. Store categories

1. **Resource reserves:** fixed bundles of wood, clay and iron.
2. **Time accelerators:** construction, research, recruitment and march-return acceleration, with explicit time saved.
3. **Growth packs:** fixed-content bundles for early, mid and late progression.
4. **Commander development:** exact quantities of commander experience and skill-up materials. Commander unlocks should be direct offers if sold; no paid random chest in the initial release.
5. **Equipment development:** fixed equipment materials and crafting resources.
6. **VIP membership:** daily claim, queue/convenience improvements and clearly enumerated bonuses. Any combat/stat bonus must be displayed numerically and balanced against free progression.
7. **Season pass:** free and premium tracks with visible reward tables and season end date.
8. **Limited-time offers:** fixed contents, fixed price, start/end time and purchase cap.
9. **Founder bundles:** one-time fixed-content offer, clearly labelled as such.

## 4. Pay-to-win boundaries

Paid progression can be faster and stronger, but it must not become an uncontrolled exploit:
- Never sell invulnerability, guaranteed wins or immunity from normal game rules.
- Any combat advantage must be expressed as a bounded, documented stat effect and included in combat balance tests.
- Avoid stacking hidden multipliers. Show combined effects in the player profile and battle report.
- Keep a viable free progression path and do not block core gameplay behind payment.
- Apply purchase caps to high-impact bundles and show them before purchase.
- Do not use paid random-reward loot boxes in the first release. Sell known contents directly.
- Do not use deceptive countdowns, fake scarcity, preselected recurring payments or misleading “free” claims.

## 5. Technical architecture — required before real money

### Server-authoritative records

- `Wallet`: account ID, currency, balance, updated timestamp, version.
- `StoreProduct`: stable product ID, locale-independent contents, price metadata, availability window, purchase cap.
- `PurchaseOrder`: order ID, account ID, provider, provider transaction ID, product ID, status, timestamps.
- `EntitlementLedger`: append-only grant/revoke entries with source order and idempotency key.
- `PremiumEffect`: typed effect, magnitude, scope, start/end timestamps and source entitlement.

### Purchase flow

1. Client requests a product catalogue and receives server-authored product details.
2. Client starts checkout with a supported platform/provider.
3. Provider confirms payment through a signed server-to-server callback or validated store receipt.
4. Server verifies signature, product, amount, currency, account mapping and transaction uniqueness.
5. Server writes the order and entitlement ledger in one database transaction.
6. Server updates wallet/effects and publishes the new state.
7. Repeated callbacks return the original result; they never grant twice.
8. Refunds/chargebacks create compensating ledger entries and revoke eligible entitlements safely.

### Security requirements

- Never accept client-submitted price, balance, payment status, product contents or effect magnitude as authoritative.
- Use idempotency keys and unique provider transaction constraints.
- Record an immutable audit trail.
- Rate-limit checkout creation and validate ownership/session.
- Keep provider secrets out of the repository and client bundle.
- Add admin tooling for reconciliation and support without allowing silent balance edits.
- Tests must cover forged success, duplicate callback, callback reordering, refund, expired offer, cap reached and concurrent purchases.

## 6. Payment providers

Do not hardcode a provider before deciding the launch platforms and merchant account. Android must use the applicable Google Play Billing flow; web checkout requires a supported payment processor and compliance review. The provider must be configured with real merchant credentials and verified in sandbox before any live purchase is enabled.

## 7. Release gates

- **Catalogue prototype:** can display products and exact contents; no checkout and no claim of payment.
- **Sandbox billing:** provider test purchases, signed verification, idempotency, refund path and receipt reconciliation all pass.
- **Production billing:** legal entity/tax/compliance, privacy disclosures, platform review, customer support/refund policy and production credentials complete.
- **Live store:** only after the above gates are approved.

## 8. Initial product catalogue (design targets, not live prices)

Prices are intentionally not fixed in this document. They must be researched for target markets, platform fees, taxes and purchasing-power differences before release. Never display these design targets as real purchasable products.

| SKU | Offer | Exact contents |
|---|---|---|
| `starter_growth_01` | Founder's Growth Pack | Fixed starter resource bundle + fixed construction accelerators |
| `builder_7d` | Builder's Charter | 7 days of the defined VIP/convenience effects |
| `research_cache_s` | Research Cache S | Fixed research materials + fixed research accelerators |
| `commander_training_s` | Commander Training S | Fixed commander XP + fixed skill materials |
| `season_pass_premium` | Premium Season Track | Premium reward track for the named season |

All quantities, effects, limits and prices must be finalized in the actual product catalogue and versioned. This specification does not create live products or process payments.
