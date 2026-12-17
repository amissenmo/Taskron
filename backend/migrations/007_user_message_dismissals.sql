CREATE TABLE IF NOT EXISTS user_message_dismissals (
    user_id     BIGINT NOT NULL,
    kind        VARCHAR(32) NOT NULL,
    message_id  BIGINT NOT NULL,
    dismissed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, kind, message_id),
    KEY user_message_dismissals_target (kind, message_id),
    CONSTRAINT fk_user_message_dismissals_user_id
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
