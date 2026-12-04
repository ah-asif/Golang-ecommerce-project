package repo

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

type UserRepo interface {
	Create(user User) (*User, error)
	Find(email, password string) (*User, error)
	//GetByID(userID int) (*User, error)
	//Update(userID int, updatedUser User) (*User, error)
	//Delete(id int) (*User, error)
}

type userRepo struct {
	userList []*User
}

func NewUserRepository() *userRepo {
	return &userRepo{}
}

func (u *userRepo) Create(user User) (*User, error) {
	if user.ID != 0 {
		return &user, nil
	}

	user.ID = len(u.userList) + 1

	u.userList = append(u.userList, &user)
	return &user, nil
}

func (u *userRepo) Find(email, password string) (*User, error) {
	for _, user := range u.userList {
		if user.Email == email && user.Password == password {
			return user, nil
		}
	}
	return nil, nil
}
