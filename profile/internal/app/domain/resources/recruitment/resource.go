package recruitment

import (
	"time"

	"winx-profile/internal/app/models/models"
)

type OpenTeamResource struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	LookingFor    []string `json:"looking_for"`
	MemberCount   int64    `json:"member_count"`
	Status        string   `json:"status"`
	RequestStatus string   `json:"request_status"`
}

func NewOpenTeamCollection(items []models.OpenTeam) []OpenTeamResource {
	out := make([]OpenTeamResource, 0, len(items))
	for _, item := range items {
		out = append(out, OpenTeamResource{
			ID: item.ID, Name: item.Name, Description: item.Description, LookingFor: item.LookingFor,
			MemberCount: item.MemberCount, Status: string(item.Status()), RequestStatus: item.RequestStatus,
		})
	}

	return out
}

type RequestResource struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Name          string    `json:"name"`
	Skills        []string  `json:"skills"`
	PreferredRole string    `json:"preferred_role"`
	Message       string    `json:"message"`
	CreatedAt     time.Time `json:"created_at"`
}

type Resource struct {
	TeamID      int64             `json:"team_id"`
	Description string            `json:"description"`
	LookingFor  []string          `json:"looking_for"`
	IsOpen      bool              `json:"is_open"`
	CanManage   bool              `json:"can_manage"`
	Requests    []RequestResource `json:"requests"`
}

func NewResource(item models.TeamRecruitment) *Resource {
	requests := make([]RequestResource, 0, len(item.Requests))
	for _, r := range item.Requests {
		requests = append(requests, RequestResource{
			ID: r.ID, UserID: r.UserID, Name: r.Name, Skills: r.Skills,
			PreferredRole: r.PreferredRole, Message: r.Message, CreatedAt: r.CreatedAt,
		})
	}

	return &Resource{
		TeamID: item.TeamID, Description: item.Description, LookingFor: item.LookingFor,
		IsOpen: item.IsOpen, CanManage: item.CanManage, Requests: requests,
	}
}
