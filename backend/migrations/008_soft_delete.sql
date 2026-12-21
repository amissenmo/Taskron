ALTER TABLE tasks
  ADD COLUMN deleted_at DATETIME NULL,
  ADD COLUMN deleted_by BIGINT NULL,
  ADD KEY tasks_deleted_at (deleted_at);

ALTER TABLE tickets
  ADD COLUMN deleted_at DATETIME NULL,
  ADD COLUMN deleted_by BIGINT NULL,
  ADD KEY tickets_deleted_at (deleted_at);

ALTER TABLE projects
  ADD COLUMN deleted_at DATETIME NULL,
  ADD COLUMN deleted_by BIGINT NULL,
  ADD KEY projects_deleted_at (deleted_at);

ALTER TABLE letters
  ADD COLUMN archived_at DATETIME NULL,
  ADD COLUMN archived_by BIGINT NULL,
  ADD KEY letters_archived_at (archived_at);
