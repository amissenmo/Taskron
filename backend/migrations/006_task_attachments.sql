-- File attachments for tasks and resolutions, plus a description on every subtask.
CREATE TABLE IF NOT EXISTS task_attachments (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    task_id BIGINT NOT NULL,
    uploader_id BIGINT,
    filename    VARCHAR(255) NOT NULL,
    stored_name VARCHAR(255) NOT NULL,
    content_type VARCHAR(255) NOT NULL DEFAULT '',
    size_bytes  BIGINT NOT NULL DEFAULT 0,
    kind        VARCHAR(255) NOT NULL DEFAULT 'task',   -- task | resolution
    note        MEDIUMTEXT NOT NULL DEFAULT (''),
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_task_attachments_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    CONSTRAINT fk_task_attachments_uploader_id FOREIGN KEY (uploader_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_task_attachments_task ON task_attachments(task_id);

-- Subtasks may carry their own description next to the title.
ALTER TABLE tasks ADD COLUMN sub_description MEDIUMTEXT NOT NULL DEFAULT ('');
