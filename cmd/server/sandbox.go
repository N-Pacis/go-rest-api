package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// structs
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRepository interface {
	GetByID(ctx context.Context, id int64) (User, error)
	Create(ctx context.Context, user User) error
}

// type PostgresRepo struct { pool *pgxpool.Pool }

// func (r *PostgresRepo) GetByID(ctx context.Context, id int64) (User, error) {
//     // ... real DB query
// }

// func (r *PostgresRepo) Create(ctx context.Context, user User) error {
//     // ... real DB insert
// }

func GetUser(id int64) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("invalid user id: %d", id)
	}
	return User{}, nil
}

func test() {
	// name := "Pacis"
	// age := 20
	// active := true
	// email := "pacisnkubito@gmail.com"

	//Explicit type
	// var count int64 = 42

	// Slices (dynamic arrays)
	// users := []User{}
	// users = append(users, newUser)

	// // Pre-allocate for performance (covered later)
	// results := make([]User, 0, 100)

	// Maps
	// cache := map[string]User{}
	// cache["key"] = user
	// val, exists := cache["key"]

	// Range loop
	// for i, user := range users {
	//     fmt.Printf("%d: %s\n", i, user.Name)
	// }

	// 	func UpdateName(u *User, name string) {
	//     u.Name = name  // modifies the original
	// }

	// user := User{Name: "Old"}
	// UpdateName(&user, "New")
	// // user.Name is now "New"

	user, err := GetUser(42)
	if err != nil {
		log.Printf("failed to get user: %v", err)
		return
	}
	fmt.Printf("User: %+v\n", user)

	fmt.Println("Hello, World!")
}
