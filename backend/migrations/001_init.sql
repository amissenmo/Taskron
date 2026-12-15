-- Initial schema. Applied once by the built-in migrator (table schema_migrations).

-- ---------- organization ----------
CREATE TABLE organizations (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(255) NOT NULL UNIQUE,
    seat_limit  INT  NOT NULL DEFAULT 50 CHECK (seat_limit > 0),
    active      TINYINT(1) NOT NULL DEFAULT TRUE,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE units (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id      BIGINT NOT NULL,
    name        VARCHAR(255) NOT NULL,
    kind        VARCHAR(255) NOT NULL DEFAULT 'dev',      -- dev | support | ops | qa | other
    seat_limit  INT  NOT NULL DEFAULT 20 CHECK (seat_limit > 0),
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (org_id, name),
    CONSTRAINT fk_units_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE
);

CREATE TABLE users (
    id              BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id          BIGINT,
    unit_id         BIGINT,
    username        VARCHAR(255) NOT NULL UNIQUE,
    password_hash   VARCHAR(255) NOT NULL,
    full_name       VARCHAR(255) NOT NULL,
    email           VARCHAR(255) NOT NULL DEFAULT '',
    phone           VARCHAR(255) NOT NULL DEFAULT '',
    role            VARCHAR(255) NOT NULL CHECK (role IN ('super_admin','org_manager','project_manager','supervisor','developer','support','customer')),
    job_title       VARCHAR(255) NOT NULL DEFAULT '',
    company         VARCHAR(255) NOT NULL DEFAULT '',     -- for customers: the client company
    active          TINYINT(1) NOT NULL DEFAULT TRUE,
    failed_logins   INT NOT NULL DEFAULT 0,
    locked_until    DATETIME,
    last_login      DATETIME,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_users_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE RESTRICT,
    CONSTRAINT fk_users_unit_id FOREIGN KEY (unit_id) REFERENCES units(id) ON DELETE SET NULL
);
CREATE INDEX users_org_role ON users(org_id, role);
CREATE INDEX users_unit ON users(unit_id);

-- ---------- projects ----------
CREATE TABLE projects (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id        BIGINT NOT NULL,
    unit_id       BIGINT,
    `key`         VARCHAR(255) NOT NULL UNIQUE,
    name          VARCHAR(255) NOT NULL,
    description   MEDIUMTEXT NOT NULL DEFAULT (''),
    methodology   VARCHAR(255) NOT NULL DEFAULT 'scrum',  -- scrum | kanban
    status        VARCHAR(255) NOT NULL DEFAULT 'active', -- active | on_hold | done | archived
    manager_id    BIGINT,   -- project manager / scrum master
    customer_id   BIGINT,
    repo_url      VARCHAR(255) NOT NULL DEFAULT '',
    budget        BIGINT NOT NULL DEFAULT 0,      -- Rial
    start_date    DATE,
    end_date      DATE,
    task_counter  INT NOT NULL DEFAULT 0,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_projects_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_projects_unit_id FOREIGN KEY (unit_id) REFERENCES units(id) ON DELETE SET NULL,
    CONSTRAINT fk_projects_manager_id FOREIGN KEY (manager_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_projects_customer_id FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX projects_org ON projects(org_id, status);

-- ---------- tasks (with subtasks + referral) ----------
CREATE TABLE tasks (
    id                BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id            BIGINT NOT NULL,
    project_id        BIGINT,
    parent_id         BIGINT,
    `key`             VARCHAR(255) NOT NULL UNIQUE,
    title             VARCHAR(255) NOT NULL,
    description       MEDIUMTEXT NOT NULL DEFAULT (''),
    type              VARCHAR(255) NOT NULL DEFAULT 'task',     -- task | bug | feature | request | support | improvement
    category          VARCHAR(255) NOT NULL DEFAULT '',         -- topic used by the agent (e.g. «پرداخت», «ورود»)
    status            VARCHAR(255) NOT NULL DEFAULT 'new',      -- new | todo | in_progress | review | done | rejected
    priority          VARCHAR(255) NOT NULL DEFAULT 'medium',   -- low | medium | high | critical
    source            VARCHAR(255) NOT NULL DEFAULT 'internal', -- internal | customer | ticket
    ticket_id         BIGINT,
    creator_id        BIGINT,
    assignee_id       BIGINT,
    current_unit_id   BIGINT,  -- where the referral chain left it
    current_holder_id BIGINT, -- who must act now (supervisor / pm / assignee)
    due_date          DATE,
    estimate_hours    NUMERIC(7,1),
    spent_hours       NUMERIC(7,1) NOT NULL DEFAULT 0,
    resolution        MEDIUMTEXT NOT NULL DEFAULT (''),          -- how it was solved: feeds the agent
    position          INT NOT NULL DEFAULT 0,
    completed_at      DATETIME,
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    search_text       MEDIUMTEXT NOT NULL DEFAULT (''),          -- normalized Persian text
    CONSTRAINT fk_tasks_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_tasks_project_id FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
    CONSTRAINT fk_tasks_parent_id FOREIGN KEY (parent_id) REFERENCES tasks(id) ON DELETE CASCADE,
    CONSTRAINT fk_tasks_creator_id FOREIGN KEY (creator_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_tasks_assignee_id FOREIGN KEY (assignee_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_tasks_current_unit_id FOREIGN KEY (current_unit_id) REFERENCES units(id) ON DELETE SET NULL,
    CONSTRAINT fk_tasks_current_holder_id FOREIGN KEY (current_holder_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX tasks_org_status   ON tasks(org_id, status);
CREATE INDEX tasks_assignee     ON tasks(assignee_id, status);
CREATE INDEX tasks_holder       ON tasks(current_holder_id, status);
CREATE INDEX tasks_creator      ON tasks(creator_id);
CREATE INDEX tasks_project      ON tasks(project_id, status, position);
CREATE INDEX tasks_parent       ON tasks(parent_id);
CREATE INDEX tasks_due          ON tasks(due_date);
CREATE INDEX tasks_created      ON tasks(created_at DESC);


CREATE TABLE task_referrals (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    task_id     BIGINT NOT NULL,
    from_user   BIGINT,
    to_user     BIGINT,
    to_unit     BIGINT,
    note        MEDIUMTEXT NOT NULL DEFAULT (''),
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_task_referrals_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    CONSTRAINT fk_task_referrals_from_user FOREIGN KEY (from_user) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_task_referrals_to_user FOREIGN KEY (to_user) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_task_referrals_to_unit FOREIGN KEY (to_unit) REFERENCES units(id) ON DELETE SET NULL
);
CREATE INDEX task_referrals_task ON task_referrals(task_id, created_at);

CREATE TABLE task_comments (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    task_id     BIGINT NOT NULL,
    author_id   BIGINT,
    body        MEDIUMTEXT NOT NULL,
    internal    TINYINT(1) NOT NULL DEFAULT FALSE,   -- hidden from customers
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_task_comments_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    CONSTRAINT fk_task_comments_author_id FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX task_comments_task ON task_comments(task_id, created_at);

CREATE TABLE task_history (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    task_id     BIGINT NOT NULL,
    user_id     BIGINT,
    field       VARCHAR(255) NOT NULL,
    old_value   MEDIUMTEXT NOT NULL DEFAULT (''),
    new_value   MEDIUMTEXT NOT NULL DEFAULT (''),
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_task_history_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    CONSTRAINT fk_task_history_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX task_history_task ON task_history(task_id, created_at DESC);

-- ---------- tickets & mail (support <-> customer) ----------
CREATE TABLE tickets (
    id                BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id            BIGINT NOT NULL,
    number            VARCHAR(255) NOT NULL UNIQUE,
    customer_id       BIGINT,
    project_id        BIGINT,
    subject           VARCHAR(255) NOT NULL,
    body              MEDIUMTEXT NOT NULL DEFAULT (''),
    category          VARCHAR(255) NOT NULL DEFAULT '',
    priority          VARCHAR(255) NOT NULL DEFAULT 'medium',
    status            VARCHAR(255) NOT NULL DEFAULT 'open',      -- open | in_progress | waiting_customer | answered | closed
    assignee_id       BIGINT,
    task_id           BIGINT,
    resolution        MEDIUMTEXT NOT NULL DEFAULT (''),
    first_response_at DATETIME,
    closed_at         DATETIME,
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    search_text       MEDIUMTEXT NOT NULL DEFAULT (''),
    CONSTRAINT fk_tickets_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_tickets_customer_id FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_tickets_project_id FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
    CONSTRAINT fk_tickets_assignee_id FOREIGN KEY (assignee_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_tickets_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL
);
CREATE INDEX tickets_org_status ON tickets(org_id, status, created_at DESC);
CREATE INDEX tickets_customer   ON tickets(customer_id, created_at DESC);
CREATE INDEX tickets_assignee   ON tickets(assignee_id, status);


CREATE TABLE ticket_messages (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    ticket_id   BIGINT NOT NULL,
    author_id   BIGINT,
    body        MEDIUMTEXT NOT NULL,
    internal    TINYINT(1) NOT NULL DEFAULT FALSE,   -- support-only note
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_ticket_messages_ticket_id FOREIGN KEY (ticket_id) REFERENCES tickets(id) ON DELETE CASCADE,
    CONSTRAINT fk_ticket_messages_author_id FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX ticket_messages_ticket ON ticket_messages(ticket_id, created_at);

-- internal mailbox ("ایمیل‌ها") between users, mainly support <-> customer; optional SMTP copy
CREATE TABLE mails (
    id                    BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id                BIGINT,
    from_id               BIGINT,
    to_id                 BIGINT,
    subject               VARCHAR(255) NOT NULL,
    body                  MEDIUMTEXT NOT NULL,
    parent_id             BIGINT,
    ticket_id             BIGINT,
    read_at               DATETIME,
    archived_by_sender    TINYINT(1) NOT NULL DEFAULT FALSE,
    archived_by_recipient TINYINT(1) NOT NULL DEFAULT FALSE,
    created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_mails_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_mails_from_id FOREIGN KEY (from_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_mails_to_id FOREIGN KEY (to_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_mails_parent_id FOREIGN KEY (parent_id) REFERENCES mails(id) ON DELETE SET NULL,
    CONSTRAINT fk_mails_ticket_id FOREIGN KEY (ticket_id) REFERENCES tickets(id) ON DELETE SET NULL
);
CREATE INDEX mails_to   ON mails(to_id, created_at DESC);
CREATE INDEX mails_from ON mails(from_id, created_at DESC);

-- ---------- supervisor: letters, code reviews, follow-ups ----------
CREATE TABLE letters (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id       BIGINT NOT NULL,
    number       VARCHAR(255) NOT NULL UNIQUE,
    title        VARCHAR(255) NOT NULL,
    body         MEDIUMTEXT NOT NULL,
    kind         VARCHAR(255) NOT NULL DEFAULT 'internal',   -- internal | request | report | contract
    from_id      BIGINT,
    reviewer_id  BIGINT,
    status       VARCHAR(255) NOT NULL DEFAULT 'submitted',  -- submitted | under_review | approved | rejected | returned
    review_note  MEDIUMTEXT NOT NULL DEFAULT (''),
    reviewed_at  DATETIME,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_letters_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_letters_from_id FOREIGN KEY (from_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_letters_reviewer_id FOREIGN KEY (reviewer_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX letters_org ON letters(org_id, status, created_at DESC);

CREATE TABLE code_reviews (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id        BIGINT NOT NULL,
    project_id    BIGINT,
    task_id       BIGINT,
    submitter_id  BIGINT,
    title         VARCHAR(255) NOT NULL,
    repo_url      VARCHAR(255) NOT NULL DEFAULT '',
    branch        VARCHAR(255) NOT NULL DEFAULT '',
    commit_ref    VARCHAR(255) NOT NULL DEFAULT '',
    description   MEDIUMTEXT NOT NULL DEFAULT (''),
    status        VARCHAR(255) NOT NULL DEFAULT 'pending',   -- pending | approved | changes_requested | rejected
    score         INT CHECK (score BETWEEN 1 AND 5),
    reviewer_id   BIGINT,
    review_note   MEDIUMTEXT NOT NULL DEFAULT (''),
    reviewed_at   DATETIME,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_code_reviews_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_code_reviews_project_id FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
    CONSTRAINT fk_code_reviews_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL,
    CONSTRAINT fk_code_reviews_submitter_id FOREIGN KEY (submitter_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_code_reviews_reviewer_id FOREIGN KEY (reviewer_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX code_reviews_org ON code_reviews(org_id, status, created_at DESC);

-- notices to management and their follow-ups ("اطلاع‌رسانی به مدیریت و پیگیری")
CREATE TABLE followups (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id       BIGINT NOT NULL,
    title        VARCHAR(255) NOT NULL,
    body         MEDIUMTEXT NOT NULL DEFAULT (''),
    severity     VARCHAR(255) NOT NULL DEFAULT 'normal',   -- info | normal | high | critical
    status       VARCHAR(255) NOT NULL DEFAULT 'open',     -- open | in_progress | resolved
    created_by   BIGINT,
    assigned_to  BIGINT,
    task_id      BIGINT,
    ticket_id    BIGINT,
    due_date     DATE,
    resolved_at  DATETIME,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_followups_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_followups_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_followups_assigned_to FOREIGN KEY (assigned_to) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_followups_task_id FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL,
    CONSTRAINT fk_followups_ticket_id FOREIGN KEY (ticket_id) REFERENCES tickets(id) ON DELETE SET NULL
);
CREATE INDEX followups_org ON followups(org_id, status, created_at DESC);

CREATE TABLE followup_notes (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    followup_id  BIGINT NOT NULL,
    author_id    BIGINT,
    body         MEDIUMTEXT NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_followup_notes_followup_id FOREIGN KEY (followup_id) REFERENCES followups(id) ON DELETE CASCADE,
    CONSTRAINT fk_followup_notes_author_id FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL
);

-- ---------- customer satisfaction & payments ----------
CREATE TABLE satisfaction (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id       BIGINT NOT NULL,
    customer_id  BIGINT,
    target_type  VARCHAR(255) NOT NULL,                 -- ticket | task | project
    target_id    BIGINT NOT NULL,
    staff_id     BIGINT,  -- who served the customer
    score        INT NOT NULL CHECK (score BETWEEN 1 AND 5),
    comment      MEDIUMTEXT NOT NULL DEFAULT (''),
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (customer_id, target_type, target_id),
    CONSTRAINT fk_satisfaction_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_satisfaction_customer_id FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_satisfaction_staff_id FOREIGN KEY (staff_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX satisfaction_org ON satisfaction(org_id, created_at DESC);
CREATE INDEX satisfaction_staff ON satisfaction(staff_id);

CREATE TABLE payments (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id       BIGINT NOT NULL,
    customer_id  BIGINT,
    project_id   BIGINT,
    amount       BIGINT NOT NULL CHECK (amount > 0),   -- Rial
    method       VARCHAR(255) NOT NULL DEFAULT 'transfer',      -- transfer | card | cheque | cash | online
    ref_no       VARCHAR(255) NOT NULL DEFAULT '',
    paid_on      DATE NOT NULL,
    status       VARCHAR(255) NOT NULL DEFAULT 'pending',       -- pending | confirmed | rejected
    note         MEDIUMTEXT NOT NULL DEFAULT (''),
    recorded_by  BIGINT,
    confirmed_by BIGINT,
    confirmed_at DATETIME,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_payments_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_payments_customer_id FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_payments_project_id FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
    CONSTRAINT fk_payments_recorded_by FOREIGN KEY (recorded_by) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_payments_confirmed_by FOREIGN KEY (confirmed_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX payments_org ON payments(org_id, paid_on DESC);
CREATE INDEX payments_customer ON payments(customer_id, paid_on DESC);

-- ---------- notifications & audit ----------
CREATE TABLE notifications (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    text        MEDIUMTEXT NOT NULL,
    link        VARCHAR(255) NOT NULL DEFAULT '',
    read_at     DATETIME,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_notifications_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX notifications_user ON notifications(user_id, created_at DESC);
CREATE INDEX notifications_unread ON notifications(user_id);

CREATE TABLE audit_logs (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT,
    username    VARCHAR(255) NOT NULL DEFAULT '',
    role        VARCHAR(255) NOT NULL DEFAULT '',
    org_id      BIGINT,
    action      VARCHAR(255) NOT NULL,
    category    VARCHAR(255) NOT NULL DEFAULT 'system',  -- auth | user | task | ticket | project | finance | agent | export | system
    entity      VARCHAR(255) NOT NULL DEFAULT '',
    entity_id   VARCHAR(255) NOT NULL DEFAULT '',
    detail      MEDIUMTEXT NOT NULL DEFAULT (''),
    ip          VARCHAR(255) NOT NULL DEFAULT '',
    user_agent  VARCHAR(255) NOT NULL DEFAULT '',
    method      VARCHAR(255) NOT NULL DEFAULT '',
    path        VARCHAR(255) NOT NULL DEFAULT '',
    status      INT  NOT NULL DEFAULT 0,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- Time indexes for the append-only audit log.

CREATE INDEX audit_created ON audit_logs(created_at DESC);
CREATE INDEX audit_cat ON audit_logs(category, created_at DESC);
CREATE INDEX audit_user ON audit_logs(user_id, created_at DESC);

-- ---------- agent: knowledge base that learns ----------
CREATE TABLE knowledge (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    org_id        BIGINT,   -- NULL = platform-wide
    title         VARCHAR(255) NOT NULL,
    problem       MEDIUMTEXT NOT NULL DEFAULT (''),
    solution      MEDIUMTEXT NOT NULL,
    category      VARCHAR(255) NOT NULL DEFAULT '',
    source_type   VARCHAR(255) NOT NULL DEFAULT 'manual',  -- task | ticket | feedback | manual
    source_id     BIGINT,
    source_unique BIGINT GENERATED ALWAYS AS (CASE WHEN source_type IN ('task','ticket') THEN source_id ELSE NULL END) STORED,
    author_id     BIGINT,
    likes         INT NOT NULL DEFAULT 0,
    dislikes      INT NOT NULL DEFAULT 0,
    uses          INT NOT NULL DEFAULT 0,
    active        TINYINT(1) NOT NULL DEFAULT TRUE,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    search_text   MEDIUMTEXT NOT NULL DEFAULT (''),
    CONSTRAINT fk_knowledge_org_id FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_knowledge_author_id FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX knowledge_source ON knowledge(source_type, source_unique);
CREATE INDEX knowledge_org  ON knowledge(org_id, active);

CREATE TABLE agent_suggestions (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id       BIGINT,
    org_id        BIGINT,
    target_type   VARCHAR(255) NOT NULL DEFAULT 'free',  -- task | ticket | free
    target_id     BIGINT,
    query         MEDIUMTEXT NOT NULL,
    answer        MEDIUMTEXT NOT NULL,
    engine        VARCHAR(255) NOT NULL DEFAULT 'db',    -- gapgpt | db
    knowledge_ids JSON NOT NULL DEFAULT (JSON_ARRAY()),
    latency_ms    INT NOT NULL DEFAULT 0,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_agent_suggestions_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX agent_suggestions_target ON agent_suggestions(target_type, target_id);
CREATE INDEX agent_suggestions_created ON agent_suggestions(created_at DESC);

CREATE TABLE agent_feedback (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    suggestion_id BIGINT NOT NULL,
    user_id       BIGINT,
    vote          SMALLINT NOT NULL CHECK (vote IN (-1, 1)),
    comment       MEDIUMTEXT NOT NULL DEFAULT (''),      -- optional: "this is how it was really solved"
    knowledge_id  BIGINT,  -- knowledge created from the comment
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (suggestion_id, user_id),
    CONSTRAINT fk_agent_feedback_suggestion_id FOREIGN KEY (suggestion_id) REFERENCES agent_suggestions(id) ON DELETE CASCADE,
    CONSTRAINT fk_agent_feedback_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_agent_feedback_knowledge_id FOREIGN KEY (knowledge_id) REFERENCES knowledge(id) ON DELETE SET NULL
);