package graph

import (
	"example/graph/model"
	"sync"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	todos []*model.Todo
	users []*model.User
	mutex sync.RWMutex
}

// NewResolver creates a new resolver with some initial data
func NewResolver() *Resolver {
	// Initialize with some sample users
	users := []*model.User{
		{ID: "1", Name: "Alice"},
		{ID: "2", Name: "Bob"},
		{ID: "3", Name: "Charlie"},
	}

	// Initialize with some sample todos
	todos := []*model.Todo{
		{ID: "1", Text: "Learn GraphQL", Done: false, User: users[0]},
		{ID: "2", Text: "Build an API", Done: true, User: users[1]},
	}

	return &Resolver{
		todos: todos,
		users: users,
	}
}
