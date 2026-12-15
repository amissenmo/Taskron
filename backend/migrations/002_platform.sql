-- Runtime settings, expert points and rewards. Added without touching existing tables.

CREATE TABLE IF NOT EXISTS app_settings (
    `key`       VARCHAR(255) PRIMARY KEY,
    `value`     VARCHAR(255) NOT NULL DEFAULT '',
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT IGNORE INTO app_settings(`key`, `value`) VALUES
    ('llm_api_key', ''),
    ('llm_base_url', 'https://api.gapgpt.ir/v1'),
    ('llm_model', 'gpt-4o-mini'),
    ('reward_threshold', '100');

-- points a manager gives an expert for a task; every row points at the unique task key
CREATE TABLE IF NOT EXISTS staff_points (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id      BIGINT NOT NULL,
    user_id     BIGINT NOT NULL,
    task_id     BIGINT,
    task_key    VARCHAR(255) NOT NULL DEFAULT '',
    points      INT NOT NULL CHECK (points BETWEEN 1 AND 100),
    note        MEDIUMTEXT NOT NULL DEFAULT (''),
    awarded_by  BIGINT,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_staff_points_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_staff_points_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_staff_points_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL,
    CONSTRAINT fk_staff_points_awarded_by FOREIGN KEY (awarded_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX staff_points_user ON staff_points(user_id, created_at DESC);
CREATE INDEX staff_points_org  ON staff_points(org_id, created_at DESC);
CREATE INDEX staff_points_task ON staff_points(task_id);

CREATE TABLE IF NOT EXISTS staff_rewards (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id      BIGINT NOT NULL,
    user_id     BIGINT NOT NULL,
    title       VARCHAR(255) NOT NULL,
    amount      BIGINT NOT NULL DEFAULT 0,
    note        MEDIUMTEXT NOT NULL DEFAULT (''),
    status      VARCHAR(255) NOT NULL DEFAULT 'granted',
    created_by  BIGINT,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_staff_rewards_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_staff_rewards_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_staff_rewards_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX staff_rewards_user ON staff_rewards(user_id, created_at DESC);
CREATE INDEX staff_rewards_org  ON staff_rewards(org_id, created_at DESC);