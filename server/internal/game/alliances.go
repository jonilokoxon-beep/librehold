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
	Name     string   `json:"name"`
	Role     string   `json:"role"` // leader | officer | member
	JoinedAt int64    `json:"joinedAt"`
	// MutedUntil is the world ms until which the member cannot write in the alliance chat.
	MutedUntil int64         `json:"mutedUntil,omitempty"`
	Help       *AllianceHelp `json:"help,omitempty"`
}

type AllianceInvite struct {
	AllianceID    string   `json:"allianceId"`
	Name          string   `json:"name"`
	Tag           string   `json:"tag"`
	InvitedBy     PlayerID `json:"invitedBy"`
	InvitedByName string   `json:"invitedByName"`
	At            int64    `json:"at"`
}

// AllianceState is a transactionally mirrored snapshot on every member's HumanState.
// The world transaction is authoritative: every membership change rewrites all member snapshots.
type AllianceState struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Tag       string           `json:"tag"`
	CreatedAt int64            `json:"createdAt"`
	Members   []AllianceMember `json:"members"`
}

var allianceTagPattern = regexp.MustCompile(`^[A-Z0-9]{2,5}$`)

func AllianceOf(h *HumanState) *AllianceState {
	if h == nil {
		return nil
	}
	return h.Alliance
}

func CreateAlliance(w World, leader PlayerID, name, tag string) error {
	p, h := w.Player(leader), w.Human(leader)
	if p == nil || !p.IsHuman || p.Status != StatusActive || h == nil {
		return Rule("humanStateMissing", nil)
	}
	if h.Alliance != nil {
		return Rule("alreadyInAlliance", nil)
	}

	name = strings.TrimSpace(name)
	tag = strings.ToUpper(strings.TrimSpace(tag))
	if n := len([]rune(name)); n < 3 || n > 24 {
		return Rule("invalidAllianceName", nil)
	}
	if !allianceTagPattern.MatchString(tag) {
		return Rule("invalidAllianceTag", nil)
	}

	for _, other := range w.Players() {
		if oh := w.Human(other.ID); oh != nil && oh.Alliance != nil &&
			(strings.EqualFold(oh.Alliance.Tag, tag) || strings.EqualFold(oh.Alliance.Name, name)) {
			return Rule("allianceNameOrTagTaken", nil)
		}
	}

	now := w.Now()
	h.Alliance = &AllianceState{
		ID:        w.NewID("alliance"),
		Name:      name,
		Tag:       tag,
		CreatedAt: now,
		Members: []AllianceMember{{
			PlayerID: leader,
			Name:     p.Name,
			Role:     "leader",
			JoinedAt: now,
		}},
	}
	w.PutHuman(leader, h)
	w.Notify(leader)
	return nil
}

func InviteToAlliance(w World, actor, target PlayerID) error {
	ah, th := w.Human(actor), w.Human(target)
	ap, tp := w.Player(actor), w.Player(target)
	if ah == nil || ah.Alliance == nil || ap == nil {
		return Rule("allianceMissing", nil)
	}
	if !allianceCanManage(ah.Alliance, actor) {
		return Rule("alliancePermissionDenied", nil)
	}
	if target == actor || th == nil || tp == nil || !tp.IsHuman || tp.Status != StatusActive {
		return Rule("allianceTargetUnavailable", nil)
	}
	if th.Alliance != nil {
		return Rule("targetAlreadyInAlliance", nil)
	}
	if len(ah.Alliance.Members) >= AllianceMaxMembers {
		return Rule("allianceFull", nil)
	}
	for _, invite := range th.AllianceInvites {
		if invite.AllianceID == ah.Alliance.ID {
			return Rule("allianceInviteExists", nil)
		}
	}
	if len(th.AllianceInvites) >= AllianceMaxInvites {
		return Rule("tooManyAllianceInvites", nil)
	}

	th.AllianceInvites = append(th.AllianceInvites, AllianceInvite{
		AllianceID:    ah.Alliance.ID,
		Name:          ah.Alliance.Name,
		Tag:           ah.Alliance.Tag,
		InvitedBy:     actor,
		InvitedByName: ap.Name,
		At:            w.Now(),
	})
	w.PutHuman(target, th)
	w.Notify(target)
	return nil
}

func AcceptAllianceInvite(w World, player PlayerID, allianceID string) error {
	h, p := w.Human(player), w.Player(player)
	if h == nil || p == nil || p.Status != StatusActive {
		return Rule("humanStateMissing", nil)
	}
	if h.Alliance != nil {
		return Rule("alreadyInAlliance", nil)
	}

	invited := false
	for _, invite := range h.AllianceInvites {
		if invite.AllianceID == allianceID {
			invited = true
			break
		}
	}
	if !invited {
		return Rule("allianceInviteMissing", nil)
	}

	var alliance *AllianceState
	for _, member := range w.Players() {
		mh := w.Human(member.ID)
		if mh != nil && mh.Alliance != nil && mh.Alliance.ID == allianceID {
			alliance = cloneAlliance(mh.Alliance)
			break
		}
	}
	if alliance == nil {
		return Rule("allianceNoLongerExists", nil)
	}
	if len(alliance.Members) >= AllianceMaxMembers {
		return Rule("allianceFull", nil)
	}

	alliance.Members = append(alliance.Members, AllianceMember{
		PlayerID: player,
		Name:     p.Name,
		Role:     "member",
		JoinedAt: w.Now(),
	})
	h.Alliance = alliance
	h.AllianceInvites = slices.DeleteFunc(h.AllianceInvites, func(inv AllianceInvite) bool {
		return inv.AllianceID == allianceID
	})
	w.PutHuman(player, h)
	w.Notify(player)
	syncAlliance(w, alliance)
	return nil
}

// RemovePlayerFromAlliance handles an account leaving or being removed from the world.
// If the departing player leads a multi-member alliance, leadership passes to the longest-serving remaining member.
func RemovePlayerFromAlliance(w World, player PlayerID) {
	h := w.Human(player)
	if h == nil || h.Alliance == nil {
		return
	}
	alliance := cloneAlliance(h.Alliance)
	if allianceIsLeader(alliance, player) && len(alliance.Members) > 1 {
		nextLeader := alliance.Members[1]
		if member := allianceMember(alliance, nextLeader.PlayerID); member != nil {
			member.Role = "leader"
		}
	}
	removeAllianceMember(alliance, player)
	h.Alliance = nil
	w.PutHuman(player, h)
	w.Notify(player)
	if len(alliance.Members) > 0 {
		syncAlliance(w, alliance)
		return
	}
	removeAllianceInvites(w, alliance.ID)
}

func LeaveAlliance(w World, player PlayerID) error {
	h := w.Human(player)
	if h == nil || h.Alliance == nil {
		return Rule("notInAlliance", nil)
	}
	alliance := cloneAlliance(h.Alliance)
	if allianceIsLeader(alliance, player) && len(alliance.Members) > 1 {
		return Rule("leaderMustTransferOrDisband", nil)
	}

	removeAllianceMember(alliance, player)
	h.Alliance = nil
	w.PutHuman(player, h)
	w.Notify(player)
	if len(alliance.Members) > 0 {
		syncAlliance(w, alliance)
	} else {
		removeAllianceInvites(w, alliance.ID)
	}
	return nil
}

func KickAllianceMember(w World, actor, target PlayerID) error {
	ah := w.Human(actor)
	if ah == nil || ah.Alliance == nil {
		return Rule("allianceMissing", nil)
	}
	alliance := cloneAlliance(ah.Alliance)
	if !allianceCanManage(alliance, actor) {
		return Rule("alliancePermissionDenied", nil)
	}
	member := allianceMember(alliance, target)
	if member == nil || target == actor || member.Role == "leader" {
		return Rule("invalidAllianceTarget", nil)
	}
	if member.Role == "officer" && !allianceIsLeader(alliance, actor) {
		return Rule("alliancePermissionDenied", nil)
	}

	th := w.Human(target)
	if th == nil {
		return Rule("allianceTargetUnavailable", nil)
	}
	th.Alliance = nil
	w.PutHuman(target, th)
	w.Notify(target)
	removeAllianceMember(alliance, target)
	syncAlliance(w, alliance)
	return nil
}

func TransferAllianceLeadership(w World, actor, target PlayerID) error {
	ah := w.Human(actor)
	if ah == nil || ah.Alliance == nil {
		return Rule("allianceMissing", nil)
	}
	alliance := cloneAlliance(ah.Alliance)
	if !allianceIsLeader(alliance, actor) {
		return Rule("alliancePermissionDenied", nil)
	}
	current, next := allianceMember(alliance, actor), allianceMember(alliance, target)
	if current == nil || next == nil || actor == target {
		return Rule("invalidAllianceTarget", nil)
	}
	current.Role = "officer"
	next.Role = "leader"
	// Keep the leader first in the roster so the role invariant is easy to inspect.
	leaderIndex := slices.IndexFunc(alliance.Members, func(member AllianceMember) bool {
		return member.PlayerID == target
	})
	if leaderIndex > 0 {
		alliance.Members[0], alliance.Members[leaderIndex] = alliance.Members[leaderIndex], alliance.Members[0]
	}
	syncAlliance(w, alliance)
	return nil
}

func SetAllianceOfficer(w World, actor, target PlayerID, officer bool) error {
	ah := w.Human(actor)
	if ah == nil || ah.Alliance == nil {
		return Rule("allianceMissing", nil)
	}
	alliance := cloneAlliance(ah.Alliance)
	if !allianceIsLeader(alliance, actor) {
		return Rule("alliancePermissionDenied", nil)
	}
	member := allianceMember(alliance, target)
	if member == nil || member.Role == "leader" || target == actor {
		return Rule("invalidAllianceTarget", nil)
	}
	if officer {
		member.Role = "officer"
	} else {
		member.Role = "member"
	}
	syncAlliance(w, alliance)
	return nil
}

// AllianceMaxMuteMinutes is one week.
const AllianceMaxMuteMinutes = 7 * 24 * 60

// MuteAllianceMember silences a member in the chat for some minutes; 0 lifts it. Officers may mute members only.
func MuteAllianceMember(w World, actor, target PlayerID, minutes int) error {
	ah := w.Human(actor)
	if ah == nil || ah.Alliance == nil {
		return Rule("allianceMissing", nil)
	}
	alliance := cloneAlliance(ah.Alliance)
	member := allianceMember(alliance, target)
	if member == nil || target == actor || member.Role == "leader" {
		return Rule("invalidAllianceTarget", nil)
	}
	if !allianceCanManage(alliance, actor) || (member.Role == "officer" && !allianceIsLeader(alliance, actor)) {
		return Rule("alliancePermissionDenied", nil)
	}
	member.MutedUntil = 0
	if minutes > 0 {
		member.MutedUntil = w.Now() + int64(min(minutes, AllianceMaxMuteMinutes))*MsPerMinute
	}
	syncAlliance(w, alliance)
	return nil
}

func allianceCanManage(alliance *AllianceState, id PlayerID) bool {
	member := allianceMember(alliance, id)
	return member != nil && (member.Role == "leader" || member.Role == "officer")
}

func allianceIsLeader(alliance *AllianceState, id PlayerID) bool {
	member := allianceMember(alliance, id)
	return member != nil && member.Role == "leader"
}

func allianceMember(alliance *AllianceState, id PlayerID) *AllianceMember {
	if alliance == nil {
		return nil
	}
	for i := range alliance.Members {
		if alliance.Members[i].PlayerID == id {
			return &alliance.Members[i]
		}
	}
	return nil
}

func removeAllianceMember(alliance *AllianceState, id PlayerID) {
	alliance.Members = slices.DeleteFunc(alliance.Members, func(member AllianceMember) bool {
		return member.PlayerID == id
	})
}

func cloneAlliance(alliance *AllianceState) *AllianceState {
	if alliance == nil {
		return nil
	}
	copy := *alliance
	copy.Members = slices.Clone(alliance.Members)
	return &copy
}

func removeAllianceInvites(w World, allianceID string) {
	for _, player := range w.Players() {
		h := w.Human(player.ID)
		if h == nil || len(h.AllianceInvites) == 0 {
			continue
		}
		before := len(h.AllianceInvites)
		h.AllianceInvites = slices.DeleteFunc(h.AllianceInvites, func(invite AllianceInvite) bool {
			return invite.AllianceID == allianceID
		})
		if len(h.AllianceInvites) != before {
			w.PutHuman(player.ID, h)
			w.Notify(player.ID)
		}
	}
}

func syncAlliance(w World, alliance *AllianceState) {
	for _, player := range w.Players() {
		h := w.Human(player.ID)
		if h == nil || allianceMember(alliance, player.ID) == nil {
			continue
		}
		h.Alliance = cloneAlliance(alliance)
		w.PutHuman(player.ID, h)
		w.Notify(player.ID)
	}
}
