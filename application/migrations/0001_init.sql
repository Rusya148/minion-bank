-- +goose Up
create table if not exists applications (
  id text primary key,
  applicant_id text not null,
  income double precision not null,
  expenses double precision not null,
  amount_requested double precision not null,
  created_at timestamp with time zone not null
);

create table if not exists processed_messages (
  message_id text primary key,
  topic text not null,
  processed_at timestamp with time zone not null
);

-- +goose Down
drop table if exists processed_messages;
drop table if exists applications;

 