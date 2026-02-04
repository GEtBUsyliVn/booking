package user

type CreateUserRest struct {
	Email    string `json:"email" binding:"required" validate:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

type UserRest struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
