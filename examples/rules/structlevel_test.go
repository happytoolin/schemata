package rules

import (
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/velotest"
)

func TestBooking(t *testing.T) {
	model := Booking{Guests: 3, Rooms: []Room{{Beds: 1, Guests: 2}, {Beds: 1, Guests: 1}}}
	velotest.Modes(t, &model, nil)

	// The struct-level rules of a room run after its field rules, and the
	// rules of the booking run after every field. structonly skips the field
	// rules of the backup room. nostructlevel skips the draft room.
	model = Booking{
		Guests: 5,
		Rooms:  []Room{{Beds: 0, Guests: 1}, {Beds: 1, Guests: 3}},
		Backup: &Room{Guests: 1},
		Draft:  &Room{Guests: 9},
	}
	velotest.Modes(t, &model, []velo.Issue{
		{Path: "/rooms/0/beds", Rule: "min"}, {Path: "/rooms/0/guests", Rule: "room_capacity"},
		{Path: "/rooms/1/guests", Rule: "room_capacity"}, {Path: "/backup/guests", Rule: "room_capacity"},
		{Path: "/guests", Rule: "booking_guests"},
	})
}
