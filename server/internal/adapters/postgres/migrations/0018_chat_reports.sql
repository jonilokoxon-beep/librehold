-- +goose Up
-- The alliance chat message a report is about, so the admin can erase it.
alter table problem_reports add column chat_id bigint;

-- +goose Down
alter table problem_reports drop column chat_id;
