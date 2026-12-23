package game_test

import (
	"testing"

	"librehold/internal/game"
	"librehold/internal/game/gametest"
)

func helpWorld(t *testing.T) (game.World, *game.Village, game.PlayerID, game.PlayerID) {
	t.Helper()
	w, v := gametest.NewTestWorld(1)
	me := game.PlayerID(v.OwnerID)
	ally := game.PlayerID("h2")
	w.PutPlayer(&game.Player{ID: ally, Name: "bea", IsHuman: true, Status: game.StatusActive})
	w.PutHuman(ally, &game.HumanState{})
	if err := game.CreateAlliance(w, me, "Dawn", "DAWN"); err != nil {
		t.Fatal(err)
	}
	if err := game.InviteToAlliance(w, me, ally); err != nil {
		t.Fatal(err)
	}
	if err := game.AcceptAllianceInvite(w, ally, w.Human(me).Alliance.ID); err != nil {
		t.Fatal(err)
	}
	v.Resources = game.Resources{Wood: 1000, Clay: 1000, Iron: 1000}
	return w, v, me, ally
}

func requestOf(w game.World, viewer, of game.PlayerID) *game.AllianceHelp {
	for _, m := range w.Human(viewer).Alliance.Members {
		if m.PlayerID == of {
			return m.Help
		}
	}
	return nil
}

func TestAllyShortensConstructionOnce(t *testing.T) {
	w, v, me, ally := helpWorld(t)
	if err := game.RequestAllianceHelp(w, me, v.ID); err == nil {
		t.Fatal("asked with an empty queue")
	}
	if _, err := game.EnqueueBuild(w, me, v.ID, game.BMain); err != nil {
		t.Fatal(err)
	}
	if _, err := game.EnqueueBuild(w, me, v.ID, game.BWood); err != nil {
		t.Fatal(err)
	}
	if err := game.RequestAllianceHelp(w, me, v.ID); err != nil {
		t.Fatal(err)
	}
	before := v.BuildQueue[0]
	second := v.BuildQueue[1].CompletesAt - v.BuildQueue[1].StartedAt
	if requestOf(w, ally, me) == nil {
		t.Fatal("the ally does not see the request")
	}
	if err := game.HelpAlly(w, me, me); err == nil {
		t.Fatal("helped themselves")
	}
	if err := game.HelpAlly(w, ally, me); err != nil {
		t.Fatal(err)
	}
	cut := before.CompletesAt - v.BuildQueue[0].CompletesAt
	want := max((before.CompletesAt-before.StartedAt)/100, 1000)
	if cut != want {
		t.Fatalf("cut %d, want %d", cut, want)
	}
	next := v.BuildQueue[1]
	if next.StartedAt != v.BuildQueue[0].CompletesAt || next.CompletesAt-next.StartedAt != second {
		t.Fatalf("the queue did not follow: %+v", v.BuildQueue)
	}
	if at, ok := w.ScheduledAt("build:" + v.ID); !ok || at != v.BuildQueue[0].CompletesAt {
		t.Fatalf("event at %d %v", at, ok)
	}
	if err := game.HelpAlly(w, ally, me); err == nil {
		t.Fatal("helped twice")
	}
}

func TestHelpEndsWithTheJob(t *testing.T) {
	w, v, me, ally := helpWorld(t)
	job, err := game.EnqueueBuild(w, me, v.ID, game.BMain)
	if err != nil {
		t.Fatal(err)
	}
	if err := game.RequestAllianceHelp(w, me, v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := game.CancelBuild(w, me, v.ID, job.ID); err != nil {
		t.Fatal(err)
	}
	if err := game.HelpAlly(w, ally, me); err == nil {
		t.Fatal("helped a cancelled job")
	}
}
