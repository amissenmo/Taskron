-- Additive changes only: task star rating, reusable job titles.
-- Existing rows keep their current values; no table is dropped or rewritten.

ALTER TABLE tasks ADD COLUMN rating SMALLINT NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN rated_by BIGINT;
ALTER TABLE tasks ADD CONSTRAINT fk_tasks_rated_by FOREIGN KEY (rated_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE tasks ADD CONSTRAINT tasks_rating_check CHECK (rating BETWEEN 0 AND 5);
CREATE INDEX tasks_rating_idx ON tasks(rating);

-- Job titles used by the Users & Roles picker. Seeded from existing users so
-- nothing has to be typed again on an installed database.
CREATE TABLE IF NOT EXISTS job_titles (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(255) NOT NULL UNIQUE,
    org_id BIGINT,
    created_by BIGINT,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_job_titles_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_job_titles_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);
INSERT IGNORE INTO job_titles(name)
SELECT DISTINCT job_title FROM users WHERE job_title <> '';
