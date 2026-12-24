package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"librehold/internal/app"
	"librehold/internal/game"
)

func (d *duel) order(t *testing.T, a *app.Account, name, body string) error {
	t.Helper()
	_, err := d.svc.Order(context.Background(), a, d.world, name, json.RawMessage(body))
	return err
}

// allied is a duel where ala leads an alliance and bartek is its member.
func allied(t *testing.T) *duel {
	t.Helper()
	d := newDuel(t)
	for _, step := range []struct {
		who        *app.Account
		name, body string
	}{{ala, "create-alliance", `{"name":"Dawn Council","tag":"DAWN"}`}, {ala, "invite-alliance-member", `{"targetId":"h2"}`}} {
		if err := d.order(t, step.who, step.name, step.body); err != nil {
			t.Fatal(err)
		}
	}
	st, err := d.svc.State(context.Background(), bartek, d.world)
	if err != nil {
		t.Fatal(err)
	}
	id := st.Human.AllianceInvites[0].AllianceID
	if err := d.order(t, bartek, "accept-alliance-invite", `{"allianceId":"`+id+`"}`); err != nil {
		t.Fatal(err)
	}
	return d
}

func ruleCode(err error) string {
	var re *game.RuleError
	if errors.As(err, &re) {
		return re.Code
	}
	return ""
}

func TestAllianceChat(t *testing.T) {
	d := allied(t)
	ctx := context.Background()
	if err := d.svc.SendAllianceChat(ctx, ala, d.world, "  hold\nthe\u202e  north "); err != nil {
		t.Fatal(err)
	}
	got, err := d.svc.AllianceChat(ctx, bartek, d.world)
	if err != nil || len(got) != 1 || got[0].Text != "hold the north" || got[0].SenderID != "h1" {
		t.Fatalf("%+v %v", got, err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("a", app.ChatMaxRunes+1)} {
		if err := d.svc.SendAllianceChat(ctx, ala, d.world, bad); err == nil {
			t.Fatalf("accepted %d characters", len(bad))
		}
	}

	// a member cannot remove the leader's message, the leader can remove a member's
	if err := d.svc.DeleteAllianceChat(ctx, bartek, d.world, got[0].ID); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("member removed it: %v", err)
	}
	if err := d.svc.SendAllianceChat(ctx, bartek, d.world, "rude"); err != nil {
		t.Fatal(err)
	}
	got, _ = d.svc.AllianceChat(ctx, ala, d.world)
	if err := d.svc.DeleteAllianceChat(ctx, ala, d.world, got[1].ID); err != nil {
		t.Fatal(err)
	}
	if got, _ = d.svc.AllianceChat(ctx, ala, d.world); len(got) != 1 {
		t.Fatalf("%+v", got)
	}
}

func TestAllianceChatIsForMembersOnly(t *testing.T) {
	d := newDuel(t)
	ctx := context.Background()
	if _, err := d.svc.AllianceChat(ctx, ala, d.world); ruleCode(err) != "notInAlliance" {
		t.Fatalf("read: %v", err)
	}
	if err := d.svc.SendAllianceChat(ctx, ala, d.world, "hello"); ruleCode(err) != "notInAlliance" {
		t.Fatalf("send: %v", err)
	}
}

func TestMutedMemberCannotWrite(t *testing.T) {
	d := allied(t)
	ctx := context.Background()
	if err := d.order(t, bartek, "mute-alliance-member", `{"targetId":"h1","minutes":60}`); err == nil {
		t.Fatal("a member muted the leader")
	}
	if err := d.order(t, ala, "mute-alliance-member", `{"targetId":"h2","minutes":60}`); err != nil {
		t.Fatal(err)
	}
	if err := d.svc.SendAllianceChat(ctx, bartek, d.world, "hello"); ruleCode(err) != "chatMuted" {
		t.Fatalf("muted member wrote: %v", err)
	}
	if err := d.order(t, ala, "mute-alliance-member", `{"targetId":"h2","minutes":0}`); err != nil {
		t.Fatal(err)
	}
	if err := d.svc.SendAllianceChat(ctx, bartek, d.world, "hello"); err != nil {
		t.Fatal(err)
	}
}

func TestAllianceChatIsRateLimited(t *testing.T) {
	d := allied(t)
	ctx := context.Background()
	var err error
	for i := 0; i < 20 && err == nil; i++ {
		err = d.svc.SendAllianceChat(ctx, ala, d.world, "spam")
	}
	if !errors.Is(err, app.ErrTooFast) {
		t.Fatalf("no limit: %v", err)
	}
}

func TestReportedChatMessageReachesTheAdminWhoRemovesIt(t *testing.T) {
	d := allied(t)
	ctx := context.Background()
	if err := d.svc.SendAllianceChat(ctx, bartek, d.world, "something vile"); err != nil {
		t.Fatal(err)
	}
	got, _ := d.svc.AllianceChat(ctx, ala, d.world)
	if err := d.svc.ReportAllianceChat(ctx, bartek, d.world, got[0].ID); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("reported their own: %v", err)
	}
	if err := d.svc.ReportAllianceChat(ctx, ala, d.world, got[0].ID+1); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("reported nothing: %v", err)
	}
	if err := d.svc.ReportAllianceChat(ctx, ala, d.world, got[0].ID); err != nil {
		t.Fatal(err)
	}
	admin := &app.Account{ID: 99, IsAdmin: true}
	list, err := d.svc.ProblemReports(ctx, admin)
	if err != nil || len(list) != 1 || list[0].Kind != "player" || list[0].ChatID != got[0].ID ||
		!strings.Contains(list[0].Text, "something vile") || !strings.Contains(list[0].Text, "h2") {
		t.Fatalf("%+v %v", list, err)
	}
	if err := d.svc.RemoveReportedChat(ctx, bartek, list[0].ID); !errors.Is(err, app.ErrForbidden) {
		t.Fatalf("a player used the admin action: %v", err)
	}
	if err := d.svc.RemoveReportedChat(ctx, admin, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if got, _ = d.svc.AllianceChat(ctx, ala, d.world); len(got) != 0 {
		t.Fatalf("still there: %+v", got)
	}
}

func TestAllianceTagIsPublic(t *testing.T) {
	d := allied(t)
	st, err := d.svc.State(context.Background(), ala, d.world)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []game.PlayerID{"h1", "h2"} {
		if got := st.Players[id].AllianceTag; got != "DAWN" {
			t.Fatalf("%s: %q", id, got)
		}
	}
}

func TestStoreIsClosedUnlessTheHostOpensIt(t *testing.T) {
	d := newDuel(t)
	if err := d.order(t, ala, "store-claim", `{}`); ruleCode(err) != "storeClosed" {
		t.Fatalf("%v", err)
	}
}
