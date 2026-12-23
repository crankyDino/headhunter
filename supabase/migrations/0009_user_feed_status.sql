-- 0009_user_feed_status.sql
-- Ticket: manual status tracking on feed items (spec user story 12,
-- Round 2 amendment "Status transitions"). The agent-driven path
-- (new -> tailored) isn't built yet; this ships the user-manual-
-- override half first — a user can mark any feed item "applied" (or
-- back to any other status) regardless of where the agent left it,
-- per the spec decision that the tracker reflects reality rather than
-- enforcing a workflow on the user.

create type feed_status as enum ('new', 'tailored', 'applied');

alter table user_feed
    add column if not exists status feed_status not null default 'new';

-- Same bare-table convention as prior migrations: applies unchanged to
-- prod or staging via search_path.
