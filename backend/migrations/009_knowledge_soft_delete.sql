ALTER TABLE knowledge
  ADD COLUMN deleted_at DATETIME NULL,
  ADD COLUMN deleted_by BIGINT NULL,
  ADD KEY knowledge_deleted_at (deleted_at);
