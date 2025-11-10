package models

import (
	"time"

	"github.com/victorlourenco/echo-oapi-template/api"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// User represents the user model
type User struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
}

// ToAPI converts User model to API User
func (u *User) ToAPI() *api.User {
	id := u.ID
	name := u.Name
	email := openapi_types.Email(u.Email)
	createdAt := u.CreatedAt
	return &api.User{
		Id:        &id,
		Name:      &name,
		Email:     &email,
		CreatedAt: &createdAt,
	}
}

// FromAPI creates a User model from API User
func FromAPI(apiUser *api.User) *User {
	if apiUser == nil {
		return nil
	}
	user := &User{}
	if apiUser.Id != nil {
		user.ID = *apiUser.Id
	}
	if apiUser.Name != nil {
		user.Name = *apiUser.Name
	}
	if apiUser.Email != nil {
		user.Email = string(*apiUser.Email)
	}
	if apiUser.CreatedAt != nil {
		user.CreatedAt = *apiUser.CreatedAt
	}
	return user
}

