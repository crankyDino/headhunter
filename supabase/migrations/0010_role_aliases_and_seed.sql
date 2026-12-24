-- 0010_role_aliases_and_seed.sql
-- Roles taxonomy, Tier 1 (deterministic title/alias matching —
-- domain.TagRoles). Adds the aliases column migration 0002 didn't
-- include, and seeds a starter set of software-engineering roles so
-- ingestion has something real to tag against immediately. Extensible
-- without a deploy (spec's "DB-managed table, not hardcoded" pattern,
-- same as remote_type's intent) — add more roles with a later
-- migration or directly in the table, no code change required.

alter table roles
    add column if not exists aliases text[] not null default '{}';

insert into roles (slug, label, aliases) values
    ('backend-engineer', 'Backend Engineer', '{}'),
    ('frontend-engineer', 'Frontend Engineer', '{}'),
    ('fullstack-engineer', 'Fullstack Engineer', '{Full Stack Engineer}'),
    ('devops-engineer', 'DevOps Engineer', '{Site Reliability Engineer,SRE,Platform Engineer}'),
    ('data-engineer', 'Data Engineer', '{}'),
    ('mobile-engineer', 'Mobile Engineer', '{iOS Engineer,Android Engineer}'),
    ('qa-engineer', 'QA Engineer', '{Quality Assurance Engineer,Test Engineer}'),
    ('engineering-manager', 'Engineering Manager', '{}'),
    ('product-manager', 'Product Manager', '{}'),
    ('designer', 'Designer', '{UX Designer,UI Designer,Product Designer}')
on conflict (slug) do update set
    label = excluded.label,
    aliases = excluded.aliases;
