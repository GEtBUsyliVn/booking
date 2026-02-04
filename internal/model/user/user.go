package user

import (
	"github.com/GEtBUsyliVn/booking/internal/repository/entity"
	"github.com/GEtBUsyliVn/booking/internal/rest/models/user"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/google/uuid"
)

type User struct {
	Id       uuid.UUID
	Email    string
	Role     string
	Password string
}

func (u *User) Entity() *entity.User {
	return &entity.User{
		Id:       u.Id,
		Email:    u.Email,
		Role:     u.Role,
		Password: u.Password,
	}
}

func (u *User) BindRestCreate(r *user.CreateUserRest) {
	u.Email = r.Email
	u.Password = r.Password
	u.Role = r.Role
}

func (u *User) Rest() *user.UserRest {
	return &user.UserRest{
		ID:    u.Id.String(),
		Email: u.Email,
		Role:  u.Role,
	}
}

func (u *User) Bind(user *entity.User) {
	u.Email = user.Email
	u.Id = user.Id
	u.Role = user.Role
}

func (u *User) BindToTokenPayload() *token.Payload {
	return &token.Payload{
		ID:    u.Id,
		Email: u.Email,
		Role:  u.Role,
	}
}
