package repo

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type User struct {
	ID       int    `json:"id" db:"id"`
	Username string `json:"username" db:"username"`
	Email    string `json:"email" db:"email"`
	Password string `json:"password" db:"password"`
	IsAdmin  bool   `json:"is_admin" db:"is_admin"`
}

type UserRepo interface {
	Create(user User) (*User, error)
	Find(email, password string) (*User, error)
	//GetByID(userID int) (*User, error)
	//Update(userID int, updatedUser User) (*User, error)
	//Delete(id int) (*User, error)
}

type userRepo struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *userRepo {
	return &userRepo{
		db: db,
	}
}

func (u *userRepo) Create(user User) (*User, error) {
	query := `
	  INSERT INTO users (
	   username,
	   email, 
	   password, 
	   is_admin
	   )

		VALUES (
		 :username,
		 :email, 
		 :password,
     	 :is_admin
    )
		RETURNING id
	`

	//Execute named query
	var userID int
	rows, err := u.db.NamedQuery(query, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		err := rows.Scan(&userID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user ID: %w", err)
		}
		user.ID = userID
	}

	return &user, nil
}

func (u *userRepo) Find(email, password string) (*User, error) {
	var user User

	query := `
		SELECT id,
		 username,
		  email, 
		  password, 
		  is_admin

		FROM users
		WHERE email = $1 AND password = $2
	`

	err := u.db.Get(&user, query, email, password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}
