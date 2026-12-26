package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"librehold/internal/app"
	"librehold/internal/game"
)

func notifyChat(b *pgx.Batch, worldID int64, players []game.PlayerID) {
	for _, p := range players {
		b.Queue(`select pg_notify($1, $2)`, updatesChannel,
			string(marshal(app.Update{WorldID: worldID, PlayerID: p, Topics: []string{app.TopicChat}})))
	}
}

func (s *Worlds) AddChat(ctx context.Context, worldID int64, m *app.ChatMessage, keep int, notify []game.PlayerID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into alliance_messages (world_id, alliance_id, sender_id, sender_name, at_ms, body)
			values ($1, $2, $3, $4, $5, $6) returning id`,
			worldID, m.AllianceID, m.SenderID, m.SenderName, m.At, m.Text).Scan(&m.ID)
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`delete from alliance_messages where world_id = $1 and alliance_id = $2 and id not in (
			select id from alliance_messages where world_id = $1 and alliance_id = $2 order by id desc limit $3)`,
			worldID, m.AllianceID, keep)
		notifyChat(b, worldID, notify)
		return tx.SendBatch(ctx, b).Close()
	})
}

func (s *Worlds) Chat(ctx context.Context, worldID int64, allianceID string, limit int) ([]app.ChatMessage, error) {
	rows, err := s.pool.Query(ctx, `select id, sender_id, sender_name, at_ms, body from (
		select * from alliance_messages where world_id = $1 and alliance_id = $2 order by id desc limit $3) newest
		order by id`, worldID, allianceID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.ChatMessage, error) {
		m := app.ChatMessage{AllianceID: allianceID}
		err := row.Scan(&m.ID, &m.SenderID, &m.SenderName, &m.At, &m.Text)
		return m, err
	})
}

func (s *Worlds) DeleteChat(ctx context.Context, worldID int64, allianceID string, id int64, sender game.PlayerID,
	notify []game.PlayerID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `delete from alliance_messages
			where world_id = $1 and ($2 = '' or alliance_id = $2) and id = $3 and ($4 = '' or sender_id = $4)`,
			worldID, allianceID, id, string(sender))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.ErrNotFound
		}
		b := &pgx.Batch{}
		notifyChat(b, worldID, notify)
		return tx.SendBatch(ctx, b).Close()
	})
}
