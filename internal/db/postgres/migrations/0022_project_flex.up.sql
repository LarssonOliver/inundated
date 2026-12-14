BEGIN;

-- Flex accounts. A project with a flex account owns two more tags: timespans
-- with the deposit tag add to its balance and timespans with the withdrawal
-- tag subtract from it. Disabling the account archives both tags and keeps
-- them, with their timespans, for when it is enabled again.
ALTER TABLE projects ADD COLUMN IF NOT EXISTS flex_deposit_tag_id UUID;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS flex_withdrawal_tag_id UUID;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS flex_disabled_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE projects ADD CONSTRAINT projects_flex_deposit_tag_id_fkey FOREIGN KEY (flex_deposit_tag_id) REFERENCES tags(id);
ALTER TABLE projects ADD CONSTRAINT projects_flex_deposit_tag_id_key UNIQUE (flex_deposit_tag_id);
ALTER TABLE projects ADD CONSTRAINT projects_flex_withdrawal_tag_id_fkey FOREIGN KEY (flex_withdrawal_tag_id) REFERENCES tags(id);
ALTER TABLE projects ADD CONSTRAINT projects_flex_withdrawal_tag_id_key UNIQUE (flex_withdrawal_tag_id);

CREATE OR REPLACE VIEW tag_owners AS
    SELECT tag_id, 'task'::text AS kind, id AS owner_id, closed_at AS archived_at
    FROM tasks
    WHERE deleted_at IS NULL
    UNION ALL
    SELECT tag_id, 'project'::text, id, archived_at
    FROM projects
    WHERE deleted_at IS NULL
    UNION ALL
    SELECT flex_deposit_tag_id, 'project_flex_deposit'::text, id, COALESCE(archived_at, flex_disabled_at)
    FROM projects
    WHERE deleted_at IS NULL AND flex_deposit_tag_id IS NOT NULL
    UNION ALL
    SELECT flex_withdrawal_tag_id, 'project_flex_withdrawal'::text, id, COALESCE(archived_at, flex_disabled_at)
    FROM projects
    WHERE deleted_at IS NULL AND flex_withdrawal_tag_id IS NOT NULL;

-- The deposit tag counts toward the project like its own tag does. The
-- withdrawal tag does not: its time is taken out of the flex balance, not
-- added to the project's total.
CREATE OR REPLACE VIEW project_effective_tags AS
    SELECT project_id, tag_id FROM project_tags
    UNION ALL
    SELECT id, tag_id FROM projects
    UNION ALL
    SELECT id, flex_deposit_tag_id FROM projects WHERE flex_deposit_tag_id IS NOT NULL;

COMMIT;
