-- +goose Up
-- +goose StatementBegin
-- Existing teams stay hidden: a team is listed only after its creator opens it.
ALTER TABLE teams
    ADD COLUMN description VARCHAR(500) NOT NULL DEFAULT '',
    ADD COLUMN looking_for JSONB        NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN is_open     BOOLEAN      NOT NULL DEFAULT FALSE;

CREATE INDEX idx_teams_open_course ON teams (course_id, id) WHERE is_open;

CREATE TABLE team_join_requests
(
    id         BIGSERIAL PRIMARY KEY,
    team_id    BIGINT       NOT NULL,
    user_id    BIGINT       NOT NULL,
    course_id  BIGINT       NOT NULL,
    message    VARCHAR(300) NOT NULL DEFAULT '',
    status     TEXT         NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT team_join_requests_team_user_key UNIQUE (team_id, user_id),
    CONSTRAINT team_join_requests_team_fkey FOREIGN KEY (team_id, course_id)
        REFERENCES teams (id, course_id) ON DELETE CASCADE,
    -- removing the course or the account removes the request
    CONSTRAINT team_join_requests_enrollment_fkey FOREIGN KEY (user_id, course_id)
        REFERENCES user_courses (user_id, course_id) ON DELETE CASCADE
);

CREATE INDEX idx_team_join_requests_user_course ON team_join_requests (user_id, course_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS team_join_requests;
DROP INDEX IF EXISTS idx_teams_open_course;
ALTER TABLE teams
    DROP COLUMN is_open,
    DROP COLUMN looking_for,
    DROP COLUMN description;
-- +goose StatementEnd
