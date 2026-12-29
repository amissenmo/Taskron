-- Image attachments for letters (JPG only, max 500 KB, stored under DATA_DIR/uploads).
CREATE TABLE IF NOT EXISTS letter_attachments (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    letter_id    BIGINT NOT NULL,
    uploader_id  BIGINT,
    filename     VARCHAR(255) NOT NULL,
    stored_name  VARCHAR(255) NOT NULL,
    content_type VARCHAR(255) NOT NULL DEFAULT '',
    size_bytes   BIGINT NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_letter_attachments_letter_id FOREIGN KEY (letter_id) REFERENCES letters(id) ON DELETE CASCADE,
    CONSTRAINT fk_letter_attachments_uploader_id FOREIGN KEY (uploader_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_letter_attachments_letter ON letter_attachments(letter_id);
