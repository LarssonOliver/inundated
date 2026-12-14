BEGIN;

DROP VIEW IF EXISTS project_effective_tags;

CREATE OR REPLACE VIEW tag_owners AS
    SELECT tag_id, 'task'::text AS kind, id AS owner_id, closed_at AS archived_at
    FROM tasks
    WHERE deleted_at IS NULL
    UNION ALL
    SELECT tag_id, 'project'::text, id, archived_at
    FROM projects
    WHERE deleted_at IS NULL;

-- The constraints go first so the tags can be deleted while the columns
-- still say which ones they are. Their links on timespans cascade.
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_flex_deposit_tag_id_key;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_flex_deposit_tag_id_fkey;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_flex_withdrawal_tag_id_key;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_flex_withdrawal_tag_id_fkey;
DELETE FROM tags t USING projects p
WHERE t.id IN (p.flex_deposit_tag_id, p.flex_withdrawal_tag_id);
ALTER TABLE projects DROP COLUMN IF EXISTS flex_deposit_tag_id;
ALTER TABLE projects DROP COLUMN IF EXISTS flex_withdrawal_tag_id;
ALTER TABLE projects DROP COLUMN IF EXISTS flex_disabled_at;

CREATE OR REPLACE VIEW project_effective_tags AS
    SELECT project_id, tag_id FROM project_tags
    UNION ALL
    SELECT id, tag_id FROM projects;

COMMIT;
