create extension if not exists "uuid-ossp";

create type task_status as enum (
    'PENDING',
    'PROCESSING',
    'FINISHED',
    'RETRY',
    'FAILED'
);

create table
    task (
        id uuid primary key default uuid_generate_v4 (),
        type varchar(50) not null,
        description text not null,
        data jsonb not null,
        metadata jsonb,
        status task_status not null default 'PENDING',
        error text,
        retry_count integer not null default 0,
        created_at timestamp not null default now (),
        updated_at timestamp not null default now (),
        finished_at timestamp,
        scheduled_for timestamp,
        next_retry_at timestamp
    );

create index idx_task_status on task (status);

create index idx_task_created_at on task (created_at);

create index idx_task_scheduled_for on task (scheduled_for)
where
    scheduled_for is not null;

create index idx_task_next_retry_at on task (next_retry_at)
where
    next_retry_at is not null;