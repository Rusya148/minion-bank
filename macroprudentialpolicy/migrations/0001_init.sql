-- +goose Up
create table if not exists policies (
  id text primary key,
  application_id text not null,
  policy_code text not null,
  selected_at timestamp with time zone not null
);

create table if not exists processed_messages (
  message_id text primary key,
  topic text not null,
  processed_at timestamp with time zone not null
);

-- +goose Down
drop table if exists processed_messages;
drop table if exists policies;

 