-- +goose Up
-- What alliance members write to each other. Player-written text stays out of the world state and the action log.
create table alliance_messages (
  id bigint generated always as identity primary key,
  world_id bigint not null references worlds (id) on delete cascade,
  alliance_id text not null,
  sender_id text not null,
  sender_name text not null,
  at_ms bigint not null,
  body text not null
);
create index alliance_messages_room on alliance_messages (world_id, alliance_id, id desc);

-- +goose Down
drop table alliance_messages;
