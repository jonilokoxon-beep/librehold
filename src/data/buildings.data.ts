import {
  BONUS_BALANCE as bonusBalance,
  BUILDINGS as buildings,
  BUILDING_BALANCE as buildingBalance,
  BUILDING_ORDER as buildingOrder,
  CIVILIZATION_PERKS as civilizationPerks,
  COMMANDER_RULES as commanderRules,
  ITEM_ORDER as itemOrder,
  ITEM_RULES as itemRules,
  STORE_OFFER_ORDER as storeOfferOrder,
  STORE_OFFERS as storeOffers,
  FIRST_PURCHASE_BONUS as firstPurchaseBonus,
  SEASON_TIERS as seasonTiers,
  CHALLENGES as challenges,
  CHALLENGE_REWARDS as challengeRewards,
  SEASON_PASS_CROWNS as seasonPassCrowns,
  VIP_SPEND as vipSpend,
  VIP_DISCOUNT as vipDiscount,
  RESOURCE_BALANCE as resourceBalance,
} from "./balance.json";
import { BUILDING_IDS, type BuildingId } from "../engine/types";

// The buildings' tables come from the server (src/data/balance.json, written by `npm run gen`); the formulas
// that use them live in server/internal/game.

export interface BuildingRequirement {
  building: BuildingId;
  level: number;
}

export interface BuildingDef {
  id: BuildingId;
  maxLevel: number;
  baseCost: { wood: number; clay: number; iron: number };
  /** Cost multipliers per resource. */
  costFactor: { wood: number; clay: number; iron: number };
  basePop: number;
  popFactor: number;
  /** Base time (s). */
  baseTimeSec: number;
  /** Points at level 1; points(L) = round(base · 1.2^(L−1)). */
  basePoints: number;
  requirements: BuildingRequirement[];
}

export const BUILDINGS = Object.fromEntries(
  BUILDING_IDS.map((id) => [id, buildings[id]]),
) as Record<BuildingId, BuildingDef>;

/** Display order in the buildings table. */
export const BUILDING_ORDER = buildingOrder as readonly BuildingId[];

export const BUILDING_BALANCE = buildingBalance;
export const RESOURCE_BALANCE = resourceBalance;
/** Bonus villages' multipliers. */
export const BONUS_BALANCE = bonusBalance;
/** Each civilization's multipliers. */
export const CIVILIZATION_PERKS = civilizationPerks;
/** Each commander's skills and what recruiting them takes. */
export const COMMANDER_RULES = commanderRules;
export const ITEM_ORDER = itemOrder;
export const STORE_OFFER_ORDER = storeOfferOrder;
export const STORE_OFFERS = storeOffers;
export const FIRST_PURCHASE_BONUS = firstPurchaseBonus;
export const SEASON_TIERS = seasonTiers;
export const CHALLENGES = challenges;
export const CHALLENGE_REWARDS = challengeRewards;
export const SEASON_PASS_CROWNS = seasonPassCrowns;
export const VIP_SPEND = vipSpend;
export const VIP_DISCOUNT = vipDiscount;
/** What each forgeable item does and costs. */
export const ITEM_RULES = itemRules;
