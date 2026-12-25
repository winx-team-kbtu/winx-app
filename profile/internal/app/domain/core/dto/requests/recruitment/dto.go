package recruitment

type ListDTO struct {
	CourseID int64 `form:"course_id" validate:"required,gt=0"`
	Limit    int64 `form:"limit" validate:"gte=0"`
	Offset   int64 `form:"offset" validate:"gte=0"`
}

type CourseDTO struct {
	CourseID int64 `form:"course_id" validate:"required,gt=0"`
}

type SaveDTO struct {
	CourseID    int64    `json:"course_id" validate:"required,gt=0"`
	Description string   `json:"description"`
	LookingFor  []string `json:"looking_for" validate:"max=20"`
	IsOpen      bool     `json:"is_open"`
}

type ApplyDTO struct {
	TeamID  int64  `json:"team_id" validate:"required,gt=0"`
	Message string `json:"message"`
}

type CancelDTO struct {
	TeamID int64 `json:"team_id" validate:"required,gt=0"`
}

type DecisionDTO struct {
	RequestID int64  `json:"request_id" validate:"required,gt=0"`
	Decision  string `json:"decision" validate:"required,oneof=accept decline"`
}
