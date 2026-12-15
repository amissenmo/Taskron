-- Task-star rating becomes the only source of performance points.
-- Additive only: existing rows keep their data and no table is rebuilt.
ALTER TABLE tasks ADD COLUMN points_awarded TINYINT(1) NOT NULL DEFAULT FALSE;
CREATE INDEX tasks_points_awarded_idx ON tasks(points_awarded);
