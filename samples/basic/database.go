package main

import "fmt"

type UserId int

func (u UserId) String() string {
	return fmt.Sprintf("%d", u)
}

type User struct {
	Id       UserId
	Email    string
	Password string
}

type Database struct {
	Users []User
}

func (d *Database) Add(user User) (*User, error) {
	user.Id = UserId(len(d.Users) + 1)
	d.Users = append(d.Users, user)
	return &user, nil
}

func (d *Database) Get(Email string) (*User, error) {
	for _, user := range d.Users {
		if user.Email == Email {
			return &user, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

var users = []User{
	{Id: 1, Email: "user1@example.com", Password: "password1"},
}

func (d *Database) CheckUserExists(u User) (bool, error) {
	for _, user := range d.Users {
		if user.Email == u.Email {
			return true, nil
		}
	}
	return false, nil
}

func NewDatabase() *Database {
	return &Database{Users: users}
}
