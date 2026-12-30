package photobooths

const (
	StatusNew       = "new"
	StatusConfirmed = "confirmed"
	StatusCompleted = "completed"
)

type Customer struct {
	ID     int    `json:"id"`
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email" binding:"required,email"`
	Phone  string `json:"phone" binding:"required"`
	Status string `json:"status"`
}

type CustomerStatusUpdate struct {
	Status string `json:"status" binding:"required,oneof=new confirmed completed"`
}

type PaginatedCustomers struct {
	Data       []Customer `json:"data"`
	Page       int        `json:"page"`
	PageSize   int        `json:"pageSize"`
	Total      int        `json:"total"`
	TotalPages int        `json:"totalPages"`
}

