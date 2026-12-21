-- 0004_listings_integrity_flags.sql
-- Ticket 08: the listing integrity gate (domain.GuardListing) flags
-- rather than silently drops or blindly trusts suspicious content (see
-- spec's "Listing integrity gate" decision). Flags need somewhere to
-- live so they can be surfaced to the user, not just logged.
alter table listings
    add column if not exists integrity_flags text[] not null default '{}';
