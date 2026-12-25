package task

type ListDTO struct {
	CourseID int64 `form:"course_id" validate:"required,gt=0"`
}

type StoreDTO struct {
	CourseID   int64   `json:"course_id" validate:"required,gt=0"`
	Title      string  `json:"title" validate:"required"`
	Status     string  `json:"status"`
	AssigneeID *int64  `json:"assignee_id" validate:"omitempty,gt=0"`
	DueDate    *string `json:"due_date"`
}

type UpdateDTO struct {
	StoreDTO
	ID int64 `json:"id" validate:"required,gt=0"`
}

type DeleteDTO struct {
	CourseID int64 `json:"course_id" validate:"required,gt=0"`
	ID       int64 `json:"id" validate:"required,gt=0"`
}
