package database

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

var users []User

func Users() []User {
	return users
}

func (u *User) Store() *User {
	if u.ID != 0 {
		return u
	}

	u.ID = len(users) + 1

	users = append(users, *u)
	return u
}
