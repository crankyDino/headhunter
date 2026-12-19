-- 0003_search_profiles_remote_types_text.sql
-- search_profiles.remote_types was remote_type[] (an array of the custom
-- enum from 0002). Under Supabase's PgBouncer transaction-pooling mode,
-- every connection runs in QueryExecModeSimpleProtocol (see
-- pool.go/ADR-0003), and pgx cannot find an encode plan for a Go slice of
-- a user-defined array type in that mode ("unable to encode ... into
-- text format for unknown type (OID 0)") — the same root cause as the
-- jsonb/[]byte issue fixed earlier, just for arrays instead of jsonb.
--
-- Switching to text[] sidesteps it entirely: it's exactly the same
-- pattern already working for role_slugs/keywords/exclusions on this
-- table. The application still only ever stores the four RemoteType
-- string values (domain.RemoteType); this is a storage-representation
-- change, not a validation relaxation.
alter table search_profiles
    alter column remote_types type text[] using remote_types::text[],
    alter column remote_types set default '{}'::text[];
