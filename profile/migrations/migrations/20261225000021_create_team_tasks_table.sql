-- +goose Up
-- +goose StatementBegin
CREATE TABLE team_tasks
(
    id          BIGSERIAL PRIMARY KEY,
    team_id     BIGINT       NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    title       VARCHAR(200) NOT NULL,
    status      TEXT         NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'doing', 'done')),
    assignee_id BIGINT,
    due_date    DATE,
    created_by  BIGINT       REFERENCES users (id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    -- only a member can be assigned; leaving the team keeps the task and unassigns it
    CONSTRAINT team_tasks_assignee_fkey FOREIGN KEY (team_id, assignee_id)
        REFERENCES team_members (team_id, user_id) ON DELETE SET NULL (assignee_id)
);

CREATE INDEX idx_team_tasks_team_id ON team_tasks (team_id);
CREATE INDEX idx_team_tasks_assignee ON team_tasks (team_id, assignee_id);
CREATE INDEX idx_team_tasks_created_by ON team_tasks (created_by);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS team_tasks;
-- +goose StatementEnd
