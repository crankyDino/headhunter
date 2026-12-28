-- 0012_role_developer_synonyms.sql
-- Tier 1 (domain.TagRoles) only matches a role's label/aliases
-- verbatim — "Senior backend developer" never matched
-- "Backend Engineer" because "Developer" wasn't an alias anywhere.
-- Adds the obvious "Developer" synonyms (and a couple of other
-- common ones) so the common case works without waiting on Tier
-- 2/3. Appends via array_agg(distinct ...) rather than overwriting
-- `aliases`, so any aliases added by hand (or by a later migration)
-- since 0010 aren't clobbered.

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['Backend Developer', 'Backend Software Engineer']) as a
) where slug = 'backend-engineer';

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['Frontend Developer']) as a
) where slug = 'frontend-engineer';

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['Full Stack Developer']) as a
) where slug = 'fullstack-engineer';

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['DevOps Developer']) as a
) where slug = 'devops-engineer';

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['Data Developer', 'ETL Engineer']) as a
) where slug = 'data-engineer';

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['Mobile Developer', 'iOS Developer', 'Android Developer']) as a
) where slug = 'mobile-engineer';

update roles set aliases = (
    select array_agg(distinct a) from unnest(aliases || array['Software Tester', 'QA Analyst']) as a
) where slug = 'qa-engineer';
