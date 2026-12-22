package game

import (
	"regexp"
	"slices"
	"strings"
)

const (
	AllianceMaxMembers = 30
	AllianceMaxInvites = 10
)

type AllianceMember struct {
	PlayerID PlayerID `json:"playerId"`
	Name string `json:"name"`
	Role string `json:"role"` // leader | officer | member
	JoinedAt int64 `json:"joinedAt"`
}

type AllianceInvite struct {
	AllianceID string `json:"allianceId"`
	Name string `json:"name"`
	Tag string `json:"tag"`
	InvitedBy PlayerID `json:"invitedBy"`
	InvitedByName string `json:"invitedByName"`
	At int64 `json:"at"`
}

// AllianceState is a transactionally mirrored snapshot on every member's HumanState.
// The world transaction is the authority: every membership change rewrites all member snapshots.
type AllianceState struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Tag string `json:"tag"`
	CreatedAt int64 `json:"createdAt"`
	Members []AllianceMember `json:"members"`
}

var allianceTagPattern = regexp.MustCompile(`^[A-Z0-9]{2,5}$`)

func AllianceOf(h *HumanState) *AllianceState {
	if h == nil { return nil }
	return h.Alliance
}

func CreateAlliance(w World, leader PlayerID, name, tag string) error {
	p := w.Player(leader)
	h := w.Human(leader)
	if p == nil || !p.IsHuman || p.Status != StatusActive || h == nil { return Rule("humanStateMissing", nil) }
	if h.Alliance != nil { return Rule("alreadyInAlliance", nil) }
	name, tag = strings.TrimSpace(name), strings.ToUpper(strings.TrimSpace(tag))
	if len([]rune(name)) < 3 || len([]rune(name)) > 24 { return Rule("invalidAllianceName", nil) }
	if !allianceTagPattern.MatchString(tag) { return Rule("invalidAllianceTag", nil) }
	for _, other := range w.Players() {
		if oh := w.Human(other.ID); oh != nil && oh.Alliance != nil && (strings.EqualFold(oh.Alliance.Tag, tag) || strings.EqualFold(oh.Alliance.Name, name)) {
			return Rule("allianceNameOrTagTaken", nil)
		}
	}
	a := &AllianceState{ID: w.NewID("alliance"), Name: name, Tag: tag, CreatedAt: w.Now(),
		Members: []AllianceMember{{PlayerID: leader, Name: p.Name, Role: "leader", JoinedAt: w.Now()}}}
	h.Alliance = a
	w.PutHuman(leader, h)
	return nil
}

func InviteToAlliance(w World, actor, target PlayerID) error {
	ah, th := w.Human(actor), w.Human(target)
	ap, tp := w.Player(actor), w.Player(target)
	if ah == nil || ah.Alliance == nil || ap == nil { return Rule("allianceMissing", nil) }
	if !allianceCanManage(ah.Alliance, actor) { return Rule("alliancePermissionDenied", nil) }
	if target == actor || th == nil || tp == nil || !tp.IsHuman || tp.Status != StatusActive { return Rule("allianceTargetUnavailable", nil) }
	if th.Alliance != nil { return Rule("targetAlreadyInAlliance", nil) }
	if len(ah.Alliance.Members) >= AllianceMaxMembers { return Rule("allianceFull", nil) }
	for _, inv := range th.AllianceInvites {
		if inv.AllianceID == ah.Alliance.ID { return Rule("allianceInviteExists", nil) }
	}
	if len(th.AllianceInvites) >= AllianceMaxInvites { return Rule("tooManyAllianceInvites", nil) }
	th.AllianceInvites = append(th.AllianceInvites, AllianceInvite{AllianceID: ah.Alliance.ID, Name: ah.Alliance.Name, Tag: ah.Alliance.Tag, InvitedBy: actor, InvitedByName: ap.Name, At: w.Now()})
	w.PutHuman(target, th)
	return nil
}

func AcceptAllianceInvite(w World, player PlayerID, allianceID string) error {
	h, p := w.Human(player), w.Player(player)
	if h == nil || p == nil || p.Status != StatusActive { return Rule("humanStateMissing", nil) }
	if h.Alliance != nil { return Rule("alreadyInAlliance", nil) }
	var invite *AllianceInvite
	for i := range h.AllianceInvites {
		if h.AllianceInvites[i].AllianceID == allianceID { invite = &h.AllianceInvites[i]; break }
	}
	if invite == nil { return Rule("allianceInviteMissing", nil) }
	var alliance *AllianceState
	var leader PlayerID
	for _, member := range w.Players() {
		mh := w.Human(member.ID)
		if mh != nil && mh.Alliance != nil && mh.Alliance.ID == allianceID {
			alliance = cloneAlliance(mh.Alliance)
			leader = alliance.Members[0].PlayerID
			break
		}
	}
	if alliance == nil { return Rule("allianceNoLongerExists", nil) }
	if len(alliance.Members) >= AllianceMaxMembers { return Rule("allianceFull", nil) }
	alliance.Members = append(alliance.Members, AllianceMember{PlayerID: player, Name: p.Name, Role: "member", JoinedAt: w.Now()})
	h.Alliance = alliance
	h.AllianceInvites = slices.DeleteFunc(h.AllianceInvites, func(i AllianceInvite) bool { return i.AllianceID == allianceID })
	w.PutHuman(player, h)
	syncAlliance(w, alliance)
	_ = leader
	return nil
}

func LeaveAlliance(w World, player PlayerID) error {
	h := w.Human(player)
	if h == nil || h.Alliance == nil { return Rule("notInAlliance", nil) }
	a := cloneAlliance(h.Alliance)
	if a.Members[0].PlayerID == player && len(a.Members) > 1 { return Rule("leaderMustTransferOrDisband", nil) }
	removeAllianceMember(a, player)
	h.Alliance = nil
	w.PutHuman(player, h)
	if len(a.Members) == 0 { return nil }
	syncAlliance(w, a)
	return nil
}

func KickAllianceMember(w World, actor, target PlayerID) error {
	ah := w.Human(actor)
	if ah == nil || ah.Alliance == nil { return Rule("allianceMissing", nil) }
	a := cloneAlliance(ah.Alliance)
	if !allianceCanManage(a, actor) { return Rule("alliancePermissionDenied", nil) }
	targetMember := allianceMember(a, target)
	if targetMember == nil || target == actor || targetMember.Role == "leader" { return Rule("invalidAllianceTarget", nil) }
	if targetMember.Role == "officer" && !allianceIsLeader(a, actor) { return Rule("alliancePermissionDenied", nil) }
	th := w.Human(target)
	if th == nil { return Rule("allianceTargetUnavailable", nil) }
	th.Alliance = nil
	w.PutHuman(target, th)
	removeAllianceMember(a, target)
	syncAlliance(w, a)
	return nil
}

func SetAllianceOfficer(w World, actor, target PlayerID, officer bool) error {
	ah := w.Human(actor)
	if ah == nil || ah.Alliance == nil { return Rule("allianceMissing", nil) }
	a := cloneAlliance(ah.Alliance)
	if !allianceIsLeader(a, actor) { return Rule("alliancePermissionDenied", nil) }
	m := allianceMember(a, target)
	if m == nil || m.Role == "leader" { return Rule("invalidAllianceTarget", nil) }
	if officer { m.Role = "officer" } else { m.Role = "member" }
	syncAlliance(w, a)
	return nil
}

func allianceCanManage(a *AllianceState, id PlayerID) bool {
	m := allianceMember(a, id)
	return m != nil && (m.Role == "leader" || m.Role == "officer")
}
func allianceIsLeader(a *AllianceState, id PlayerID) bool {
	m := allianceMember(a, id)
	return m != nil && m.Role == "leader"
}
func allianceMember(a *AllianceState, id PlayerID) *AllianceMember {
	if a == nil { return nil }
	for i := range a.Members { if a.Members[i].PlayerID == id { return &a.Members[i] } }
	return nil
}
func removeAllianceMember(a *AllianceState, id PlayerID) {
	a.Members = slices.DeleteFunc(a.Members, func(m AllianceMember) bool { return m.PlayerID == id })
}
func cloneAlliance(a *AllianceState) *AllianceState {
	if a == nil { return nil }
	c := *a
	c.Members = slices.Clone(a.Members)
	return &c
}
func syncAlliance(w World, a *AllianceState) {
	for _, p := range w.Players() {
		h := w.Human(p.ID)
		if h == nil { continue }
		if allianceMember(a, p.ID) != nil {
			h.Alliance = cloneAlliance(a)
			w.PutHuman(p.ID, h)
		}
	}
}
