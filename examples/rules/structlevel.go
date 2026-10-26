package rules

import "github.com/happytoolin/velo"

// Booking has struct-level rules. Velo calls StructIssues after the field
// rules of the struct, as go-playground calls a function from
// RegisterStructValidation. The method reports paths relative to the struct.
type Booking struct {
	Guests int    `json:"guests" velo:"min=1" validate:"min=1"`
	Rooms  []Room `json:"rooms" velo:"required,dive" validate:"required,dive"`
	// structonly skips the fields of the room but keeps its struct-level
	// rules. nostructlevel skips both.
	Backup *Room `json:"backup" velo:"omitempty,structonly" validate:"omitempty,structonly"`
	Draft  *Room `json:"draft" velo:"omitempty,nostructlevel" validate:"omitempty,nostructlevel"`
}

// StructIssues reports a guest count that differs from the sum of the rooms.
func (b Booking) StructIssues() []velo.Issue {
	sum := 0
	for _, room := range b.Rooms {
		sum += room.Guests
	}
	if sum != b.Guests {
		return []velo.Issue{{Path: "/guests", Rule: "booking_guests"}}
	}
	return nil
}

type Room struct {
	Beds   int `json:"beds" velo:"min=1" validate:"min=1"`
	Guests int `json:"guests"`
}

// StructIssues reports a room with more than two guests for each bed.
func (r *Room) StructIssues() []velo.Issue {
	if r.Guests > 2*r.Beds {
		return []velo.Issue{{Path: "/guests", Rule: "room_capacity"}}
	}
	return nil
}
