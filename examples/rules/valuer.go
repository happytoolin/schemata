package rules

import (
	"database/sql"
	"database/sql/driver"
)

// The valuer directives name types whose Value method gives the value that
// the rules check, as go-playground's RegisterCustomTypeFunc does with
// ValidateValuerType.
//velo:valuer Nickname
//velo:valuer sql.NullString

// Nickname is empty when the user has not chosen one.
type Nickname struct {
	Text string `json:"text"`
}

// Value returns nil for an empty nickname.
func (n Nickname) Value() (driver.Value, error) {
	if n.Text == "" {
		return nil, nil
	}
	return n.Text, nil
}

// Account checks presence through the Value methods. Email is absent when
// Valid is false, and also when String is empty.
type Account struct {
	Nickname Nickname       `json:"nickname" velo:"required" validate:"required"`
	Email    sql.NullString `json:"email"`
	Phone    string         `json:"phone" velo:"required_without=Email" validate:"required_without=Email"`
	Aliases  []Nickname     `json:"aliases" velo:"omitempty,dive,required" validate:"omitempty,dive,required"`
}
