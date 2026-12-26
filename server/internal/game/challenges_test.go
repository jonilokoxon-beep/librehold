package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func TestChallenges(t *testing.T) {
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	v.Resources = game.Resources{}
	cur := game.ChallengeNow(w, me)
	def := game.ChallengeDefs[cur.Index]
	h := w.Human(me)
	add := func(n int) { game.AddChallengeStat(&h.Stats, def.Metric, n) }

	if err := game.ClaimChallengeReward(w, me, v.ID, 0); err == nil {
		t.Fatal("claimed without joining")
	}
	add(100) // done before joining, so it does not count
	if err := game.JoinChallenge(w, me); err != nil {
		t.Fatal(err)
	}
	if err := game.JoinChallenge(w, me); err == nil {
		t.Fatal("joined twice")
	}
	if got := game.ChallengeNow(w, me); !got.Joined || got.Progress != 0 {
		t.Fatalf("got %+v", got)
	}
	if err := game.ClaimChallengeReward(w, me, v.ID, 0); err == nil {
		t.Fatal("claimed an unreached goal")
	}
	add(def.Goals[0])
	if err := game.ClaimChallengeReward(w, me, v.ID, 0); err != nil {
		t.Fatal(err)
	}
	if v.Resources.Iron != game.ChallengeRewards[0] {
		t.Fatalf("got %+v", v.Resources)
	}
	if err := game.ClaimChallengeReward(w, me, v.ID, 0); err == nil {
		t.Fatal("claimed twice")
	}
	for _, bad := range []int{-1, len(def.Goals)} {
		if err := game.ClaimChallengeReward(w, me, v.ID, bad); err == nil {
			t.Fatal("unknown goal")
		}
	}

	// The next round is another event and starts from nothing.
	gametest.Advance(w, cur.EndsAt-w.Now())
	next := game.ChallengeNow(w, me)
	if next.Index == cur.Index || next.Joined || next.Progress != 0 || len(next.Claimed) != 0 {
		t.Fatalf("got %+v", next)
	}
	if err := game.ClaimChallengeReward(w, me, v.ID, 1); err == nil {
		t.Fatal("claimed from an event that ended")
	}
}
