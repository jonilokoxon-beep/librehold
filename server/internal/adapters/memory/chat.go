package memory

import (
	"context"
	"slices"
	"sync"

	"librehold/internal/app"
	"librehold/internal/game"
)

type chats struct {
	mu     sync.Mutex
	nextID int64
	byRoom map[chatRoom][]app.ChatMessage
}

type chatRoom struct {
	world    int64
	alliance string
}

func (s *Worlds) AddChat(_ context.Context, worldID int64, m *app.ChatMessage, keep int, notify []game.PlayerID) error {
	if _, err := s.get(worldID); err != nil {
		return err
	}
	s.chats.mu.Lock()
	s.chats.nextID++
	m.ID = s.chats.nextID
	if s.chats.byRoom == nil {
		s.chats.byRoom = map[chatRoom][]app.ChatMessage{}
	}
	room := chatRoom{worldID, m.AllianceID}
	all := append(s.chats.byRoom[room], *m)
	s.chats.byRoom[room] = slices.Clone(all[max(0, len(all)-keep):])
	s.chats.mu.Unlock()
	s.chatChanged(worldID, notify)
	return nil
}

func (s *Worlds) Chat(_ context.Context, worldID int64, allianceID string, limit int) ([]app.ChatMessage, error) {
	s.chats.mu.Lock()
	defer s.chats.mu.Unlock()
	all := s.chats.byRoom[chatRoom{worldID, allianceID}]
	return slices.Clone(all[max(0, len(all)-limit):]), nil
}

func (s *Worlds) DeleteChat(_ context.Context, worldID int64, allianceID string, id int64, sender game.PlayerID,
	notify []game.PlayerID) error {
	s.chats.mu.Lock()
	found := false
	for room, all := range s.chats.byRoom {
		if room.world != worldID || (allianceID != "" && room.alliance != allianceID) {
			continue
		}
		i := slices.IndexFunc(all, func(m app.ChatMessage) bool { return m.ID == id && (sender == "" || m.SenderID == sender) })
		if i >= 0 {
			s.chats.byRoom[room], found = slices.Delete(all, i, i+1), true
			break
		}
	}
	s.chats.mu.Unlock()
	if !found {
		return app.ErrNotFound
	}
	s.chatChanged(worldID, notify)
	return nil
}

func (s *Worlds) chatChanged(worldID int64, players []game.PlayerID) {
	for _, p := range players {
		s.updates.Publish(app.Update{WorldID: worldID, PlayerID: p, Topics: []string{app.TopicChat}})
	}
}
