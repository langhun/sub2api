-- The rewritten bundled articles supersede every revision of the previous edition.
-- Keep their original status, content and review metadata available in history.
ALTER TABLE custom_docs_revisions
    ADD COLUMN archived BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE custom_docs_revisions
    ALTER COLUMN archived SET DEFAULT FALSE;
