package game

import (
	"slices"
	"time"
)

// Events take turns for as long as the world runs. A player joins the current one, and only what they do after
// joining counts towards its goals.

type ChallengeMetric string

const (
	ChallengeBattles  ChallengeMetric = "battles"
	ChallengeScouting ChallengeMetric = "scouting"
	ChallengeTrade    ChallengeMetric = "trade"
)

type ChallengeDef struct {
	ID     string          `json:"id"`
	Metric ChallengeMetric `json:"metric"`
	Goals  []int           `json:"goals"`
}

var ChallengeDefs = []ChallengeDef{
	{"warpath", ChallengeBattles, []int{3, 10, 25}},
	{"watchers", ChallengeScouting, []int{3, 8, 20}},
	{"caravans", ChallengeTrade, []int{3, 8, 20}},
}

// ChallengeRewards is what each goal gives of every resource.
var ChallengeRewards = []float64{300, 800, 2000}

const (
	challengeLength    = 72 * time.Hour // at world speed 1
	challengeMinLength = 10 * time.Minute
)

type ChallengeState struct {
	Round   int64 `json:"round"`
	Base    int   `json:"base"`
	Claimed []int `json:"claimed,omitempty"`
}

// ChallengeView is the current event as one player sees it.
type ChallengeView struct {
	Index    int   `json:"index"`
	EndsAt   int64 `json:"endsAt"`
	Joined   bool  `json:"joined"`
	Progress int   `json:"progress"`
	Claimed  []int `json:"claimed,omitempty"`
}

func challengeStat(s *PlayerStats, m ChallengeMetric) *int {
	switch m {
	case ChallengeBattles:
		return &s.BattlesWon
	case ChallengeScouting:
		return &s.ScoutsSent
	default:
		return &s.TradesSent
	}
}

// AddChallengeStat raises the counter an event watches; tests use it.
func AddChallengeStat(s *PlayerStats, m ChallengeMetric, n int) { *challengeStat(s, m) += n }

func challengeRound(w World) (round, length int64) {
	length = max(int64(float64(challengeLength.Milliseconds())/w.Config().WorldSpeed), challengeMinLength.Milliseconds())
	return w.Now() / length, length
}

// ChallengeNow is nil for a bot.
func ChallengeNow(w World, actor PlayerID) *ChallengeView {
	h := w.Human(actor)
	if h == nil {
		return nil
	}
	round, length := challengeRound(w)
	i := int(round % int64(len(ChallengeDefs)))
	view := &ChallengeView{Index: i, EndsAt: (round + 1) * length}
	if e := h.Challenge; e != nil && e.Round == round {
		view.Joined, view.Claimed = true, e.Claimed
		view.Progress = max(0, *challengeStat(&h.Stats, ChallengeDefs[i].Metric)-e.Base)
	}
	return view
}

func JoinChallenge(w World, actor PlayerID) error {
	h, now := w.Human(actor), ChallengeNow(w, actor)
	if h == nil {
		return Rule("invalid", nil)
	}
	if now.Joined {
		return Rule("eventJoined", nil)
	}
	round, _ := challengeRound(w)
	h.Challenge = &ChallengeState{Round: round, Base: *challengeStat(&h.Stats, ChallengeDefs[now.Index].Metric)}
	return nil
}

// ClaimChallengeReward gives one reached goal's resources, once. Nothing is used up if none would fit.
func ClaimChallengeReward(w World, actor PlayerID, villageID string, goal int) error {
	v, err := ownsVillage(w, actor, villageID, "claim-challenge")
	if err != nil {
		return err
	}
	h, now := w.Human(actor), ChallengeNow(w, actor)
	if h == nil || goal < 0 || goal >= len(ChallengeRewards) {
		return Rule("invalid", nil)
	}
	if !now.Joined {
		return Rule("eventNotJoined", nil)
	}
	need := ChallengeDefs[now.Index].Goals[goal]
	if now.Progress < need {
		return Rule("eventNotReached", map[string]any{"n": need})
	}
	if slices.Contains(now.Claimed, goal) {
		return Rule("eventClaimed", nil)
	}
	Touch(w, v)
	if !addResources(v, ChallengeRewards[goal]) {
		return Rule("storeFull", nil)
	}
	next := *h.Challenge
	next.Claimed = append(slices.Clone(next.Claimed), goal)
	h.Challenge = &next
	return nil
}
