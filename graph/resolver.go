package graph

import (
	"sync"

	"example.com/go-gqlgen-sample/graph/model"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	mu         sync.Mutex
	todos      []*model.Todo
	users      map[string]*model.User
	nextTodoID int
}

func (r *Resolver) ensureSeedData() {
	if r.users != nil {
		return
	}

	r.users = map[string]*model.User{
		"1": {ID: "1", Name: "Taro"},
		"2": {ID: "2", Name: "Hanako"},
	}
	r.todos = []*model.Todo{
		{ID: "1", Text: "Learn GraphQL basics", Done: false, User: r.users["1"]},
	}
	r.nextTodoID = 2
}
