package models

import "time"

// TeamRecruitment is what a team shows about itself in the course catalogue.
type TeamRecruitment struct {
	TeamID      int64
	Description string
	LookingFor  []string
	IsOpen      bool
	CanManage   bool
	Requests    []TeamJoinRequest
}

// TeamJoinRequest is a pending request together with the applicant's academic profile.
type TeamJoinRequest struct {
	ID            int64
	UserID        int64
	Name          string
	Skills        []string
	PreferredRole string
	Message       string
	CreatedAt     time.Time
}

// OpenTeam is a catalogue entry. It never carries the join code.
type OpenTeam struct {
	ID            int64
	Name          string
	Description   string
	LookingFor    []string
	MemberCount   int64
	RequestStatus string
}

func (t OpenTeam) Status() TeamStatus {
	return TeamStatusForSize(t.MemberCount)
}
