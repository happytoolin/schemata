package rules

import "github.com/happytoolin/velo"

// Booking has struct-level rules. Velo calls AppendStructIssues after the
// field rules of the struct, as go-playground calls a function from
// RegisterStructValidation. The method reports paths relative to the struct.
type Booking struct {
	Guests int    `json:"guests" velo:"min=1" validate:"min=1"`
	Rooms  []Room `json:"rooms" velo:"required,dive" validate:"required,dive"`
	// structonly skips the fields of the room but keeps its struct-level
	// rules. nostructlevel skips both.
	Backup *Room `json:"backup" velo:"omitempty,structonly" validate:"omitempty,structonly"`
	Draft  *Room `json:"draft" velo:"omitempty,nostructlevel" validate:"omitempty,nostructlevel"`
}

// AppendStructIssues reports a guest count that differs from the sum of the
// rooms.
func (b Booking) AppendStructIssues(dst []velo.Issue) []velo.Issue {
	sum := 0
	for _, room := range b.Rooms {
		sum += room.Guests
	}
	if sum != b.Guests {
		dst = append(dst, velo.Issue{Path: "/guests", Rule: "booking_guests"})
	}
	return dst
}

type Room struct {
	Beds   int `json:"beds" velo:"min=1" validate:"min=1"`
	Guests int `json:"guests"`
}

// AppendStructIssues reports a room with more than two guests for each bed.
func (r *Room) AppendStructIssues(dst []velo.Issue) []velo.Issue {
	if r.Guests > 2*r.Beds {
		dst = append(dst, velo.Issue{Path: "/guests", Rule: "room_capacity"})
	}
	return dst
}
