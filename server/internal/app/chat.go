package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"librehold/internal/game"
)

// Alliance chat is player-written text, so it is kept apart from the game: it never enters the world state or the
// action log, and leaders and officers can remove it.

const (
	ChatMaxRunes = 300
	// ChatKeep is how many messages an alliance keeps; older ones are erased.
	ChatKeep      = 200
	chatPerMinute = 12
)

type ChatMessage struct {
	ID         int64         `json:"id"`
	AllianceID string        `json:"-"`
	SenderID   game.PlayerID `json:"senderId"`
	SenderName string        `json:"senderName"`
	At         int64         `json:"at"` // wall ms
	Text       string        `json:"text"`
}

// ChatStore keeps alliance messages. Both changes notify the given players with TopicChat.
type ChatStore interface {
	// AddChat sets m.ID, stores it and erases all but the alliance's newest keep messages.
	AddChat(ctx context.Context, worldID int64, m *ChatMessage, keep int, notify []game.PlayerID) error
	// Chat is the alliance's newest messages, oldest first.
	Chat(ctx context.Context, worldID int64, allianceID string, limit int) ([]ChatMessage, error)
	// DeleteChat erases one message; a non-empty sender limits it to that player's own, and an empty alliance, for
	// the admin, matches any. ErrNotFound otherwise.
	DeleteChat(ctx context.Context, worldID int64, allianceID string, id int64, sender game.PlayerID, notify []game.PlayerID) error
}

type chatter struct {
	me       game.PlayerID
	name     string
	alliance string
	role     string
	muted    int64
	now      int64 // world ms
	members  []game.PlayerID
}

// chatter is the account's place in its alliance, read from the world as it stands.
func (s *Service) chatter(ctx context.Context, acct *Account, worldID int64) (c chatter, err error) {
	err = s.view(ctx, acct, worldID, func(w WorldTx, me game.PlayerID) error {
		a := game.AllianceOf(w.Human(me))
		if a == nil {
			return game.Rule("notInAlliance", nil)
		}
		c = chatter{me: me, alliance: a.ID, now: w.Now()}
		for _, m := range a.Members {
			c.members = append(c.members, m.PlayerID)
			if m.PlayerID == me {
				c.name, c.role, c.muted = m.Name, m.Role, m.MutedUntil
			}
		}
		return nil
	})
	return c, err
}

// AllianceChat is what the account's alliance wrote; only members get any of it.
func (s *Service) AllianceChat(ctx context.Context, acct *Account, worldID int64) ([]ChatMessage, error) {
	c, err := s.chatter(ctx, acct, worldID)
	if err != nil {
		return nil, err
	}
	out, err := s.worlds.Chat(ctx, worldID, c.alliance, ChatKeep)
	if out == nil {
		out = []ChatMessage{}
	}
	return out, err
}

// chatText is the message as it is kept: one line, without control or invisible formatting characters.
func chatText(text string) (string, bool) {
	text = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, text)), " ")
	n := len([]rune(text))
	return text, n > 0 && n <= ChatMaxRunes
}

// SendAllianceChat stores one message from a member who is not muted.
func (s *Service) SendAllianceChat(ctx context.Context, acct *Account, worldID int64, text string) error {
	text, ok := chatText(text)
	if !ok {
		return &ErrValidation{Field: "text", Code: "invalid"}
	}
	c, err := s.chatter(ctx, acct, worldID)
	if err != nil {
		return err
	}
	if c.muted > c.now {
		return game.Rule("chatMuted", nil)
	}
	switch ok, err := s.take(ctx, limit{kind: "chat", window: time.Minute, max: chatPerMinute}, strconv.FormatInt(acct.ID, 10)); {
	case err != nil:
		return err
	case !ok:
		return ErrTooFast
	}
	m := &ChatMessage{AllianceID: c.alliance, SenderID: c.me, SenderName: c.name, At: s.clock.NowMs(), Text: text}
	return s.worlds.AddChat(ctx, worldID, m, ChatKeep, c.members)
}

// DeleteAllianceChat lets an author take a message back, and a leader or officer remove anyone's.
func (s *Service) DeleteAllianceChat(ctx context.Context, acct *Account, worldID, id int64) error {
	c, err := s.chatter(ctx, acct, worldID)
	if err != nil {
		return err
	}
	only := c.me
	if c.role == "leader" || c.role == "officer" {
		only = ""
	}
	return s.worlds.DeleteChat(ctx, worldID, c.alliance, id, only, c.members)
}

// ReportAllianceChat sends a copy of another member's message to the admin. The server writes the copy, so a reporter
// cannot put words in anyone's mouth.
func (s *Service) ReportAllianceChat(ctx context.Context, acct *Account, worldID, id int64) error {
	c, err := s.chatter(ctx, acct, worldID)
	if err != nil {
		return err
	}
	list, err := s.worlds.Chat(ctx, worldID, c.alliance, ChatKeep)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(list, func(m ChatMessage) bool { return m.ID == id && m.SenderID != c.me })
	if i < 0 {
		return ErrNotFound
	}
	key := "chat:" + strconv.FormatInt(acct.ID, 10)
	switch ok, err := s.take(ctx, reportLimit, key); {
	case err != nil:
		return err
	case !ok:
		return ErrTooManyReports
	}
	r := &ProblemReport{CreatedAt: s.wall(), Kind: "player", AccountID: acct.ID, WorldID: worldID, ChatID: id,
		Screen: "alliance chat",
		Text:   fmt.Sprintf("Reported chat message by %s (%s):\n%s", list[i].SenderName, list[i].SenderID, list[i].Text)}
	if row, err := s.worlds.Get(ctx, worldID); err == nil {
		r.WorldName = row.Name
	}
	if err := s.accounts.AddProblemReport(ctx, r); err != nil {
		return errors.Join(err, s.giveBack(ctx, reportLimit, key))
	}
	return nil
}

// RemoveReportedChat lets the admin erase the message a report is about.
func (s *Service) RemoveReportedChat(ctx context.Context, actor *Account, reportID int64) error {
	list, err := s.ProblemReports(ctx, actor)
	if err != nil {
		return err
	}
	for _, r := range list {
		if r.ID == reportID && r.ChatID != 0 {
			return s.worlds.DeleteChat(ctx, r.WorldID, "", r.ChatID, "", nil)
		}
	}
	return ErrNotFound
}
