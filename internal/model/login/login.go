package login

import "github.com/GEtBUsyliVn/booking/internal/rest/models/login"

type Login struct {
	Email    string
	Password string
}

func (l *Login) BindRestLogin(r *login.LoginRest) {
	l.Email = r.Email
	l.Password = r.Password
}
