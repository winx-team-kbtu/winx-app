# Team catalogue, join requests and tasks

The **Команда** page has three tabs: the student's own team, its task board and the teams of the
selected course that are looking for members.

## Catalogue and join requests

A team is hidden by default. Its creator opens recruitment, describes the project and lists up to
five roles. The catalogue shows open teams with free seats to students who selected the course.
It never returns join codes or member names.

A student without a team can send one request per team and withdraw it while it is pending. Only the
team creator sees the requests and can accept or decline them. A declined student cannot apply to
the same team again, but can still use its code or an invitation.

Accepting a request takes the same team row lock as joining by code and invitations, so the limit of
five members holds under concurrent accepts. Joining any team, by any path, withdraws the student's
other pending requests for that course (`team.AddMember`).

## Task board

Every member can add, edit, move and delete tasks. A task has a title, a status (`todo`, `doing`,
`done`), an optional assignee and an optional deadline. The assignee must be a team member; when
they leave, the task stays without an assignee. A team can have up to 100 tasks.

## QR code

**Код команды** shows a QR code with the link `/team/teams?join=<code>`. Opening it fills in the
code and asks for confirmation. Signed-out students return to the link after signing in or
registering. The course must be selected in the student's profile.

## API

All paths are under `/api/v1/profile/academic/teams`.

| Method and path | Purpose |
|---|---|
| `GET /open?course_id&limit&offset` | Teams that are recruiting |
| `GET /recruitment?course_id` | Settings of the caller's team; requests for its creator |
| `PUT /recruitment` | Save `description`, `looking_for`, `is_open` |
| `POST /requests` | Apply: `team_id`, `message` |
| `POST /requests/cancel` | Withdraw a pending request: `team_id` |
| `POST /requests/decision` | `request_id`, `decision` (`accept` or `decline`) |
| `GET /tasks?course_id` | Tasks of the caller's team |
| `POST /tasks`, `PUT /tasks` | Create or update a task |
| `POST /tasks/delete` | Delete: `course_id`, `id` |

The tables are created by profile migrations `20261225000020` and `20261225000021`. The assignee
foreign key needs PostgreSQL 15 or newer; every Compose file uses 16.
