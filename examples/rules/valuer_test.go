package rules

import (
	"database/sql"
	"testing"

	"github.com/happytoolin/velo"
)

func TestAccount(t *testing.T) {
	model := Account{Nickname: Nickname{"velo"}, Email: sql.NullString{String: "a@example.com", Valid: true}, Aliases: []Nickname{{"v"}}}
	assertDurationModes(t, &model, nil)

	model = Account{Email: sql.NullString{Valid: true}, Aliases: []Nickname{{"v"}, {}}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/nickname", Rule: "required"}, {Path: "/phone", Rule: "required_without"}, {Path: "/aliases/1", Rule: "required"},
	})
}
