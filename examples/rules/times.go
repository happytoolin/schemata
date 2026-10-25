package rules

import "time"

type TimePresence struct {
	Value   time.Time  `json:"value" velo:"required" validate:"required"`
	Pointer *time.Time `json:"pointer" velo:"required" validate:"required"`
	Text    string     `json:"text" velo:"required_with=Value" validate:"required_with=Value"`
}

type TimeComparisons struct {
	Anchor    time.Time `json:"anchor"`
	Equal     time.Time `json:"equal" velo:"eqfield=Anchor" validate:"eqfield=Anchor"`
	Different time.Time `json:"different" velo:"nefield=Anchor" validate:"nefield=Anchor"`
	Before    time.Time `json:"before" velo:"ltfield=Anchor" validate:"ltfield=Anchor"`
	NotAfter  time.Time `json:"not_after" velo:"ltefield=Anchor" validate:"ltefield=Anchor"`
	After     time.Time `json:"after" velo:"gtfield=Anchor" validate:"gtfield=Anchor"`
	NotBefore time.Time `json:"not_before" velo:"gtefield=Anchor" validate:"gtefield=Anchor"`
}

type TimePointerComparisons struct {
	Anchor *time.Time `json:"anchor"`
	Value  *time.Time `json:"value" velo:"eqfield=Anchor" validate:"eqfield=Anchor"`
	End    *time.Time `json:"end" velo:"gtfield=Anchor" validate:"gtfield=Anchor"`
}

type TimeClock struct {
	Future      time.Time  `json:"future" velo:"gt" validate:"gt"`
	FutureEqual *time.Time `json:"future_equal" velo:"gte" validate:"gte"`
	Past        time.Time  `json:"past" velo:"lt" validate:"lt"`
	PastEqual   *time.Time `json:"past_equal" velo:"lte" validate:"lte"`
}

type TimeOmission struct {
	Empty time.Time  `json:"empty" velo:"omitempty,gt" validate:"omitempty,gt"`
	Zero  *time.Time `json:"zero" velo:"omitzero,gt" validate:"omitzero,gt"`
	Nil   *time.Time `json:"nil" velo:"omitnil,gt" validate:"omitnil,gt"`
}

type TimeTraversal struct {
	List   []time.Time           `json:"list" velo:"dive,required" validate:"dive,required"`
	Values map[string]*time.Time `json:"values" velo:"dive,required" validate:"dive,required"`
}

type TimePathAnchor struct {
	Value *time.Time
}

type TimePaths struct {
	Anchor    *TimePathAnchor `json:"anchor" velo:"-" validate:"-"`
	Equal     time.Time       `json:"equal" velo:"eqcsfield=Anchor.Value" validate:"eqcsfield=Anchor.Value"`
	Different time.Time       `json:"different" velo:"necsfield=Anchor.Value" validate:"necsfield=Anchor.Value"`
	Before    time.Time       `json:"before" velo:"ltcsfield=Anchor.Value" validate:"ltcsfield=Anchor.Value"`
	NotAfter  time.Time       `json:"not_after" velo:"ltecsfield=Anchor.Value" validate:"ltecsfield=Anchor.Value"`
	After     time.Time       `json:"after" velo:"gtcsfield=Anchor.Value" validate:"gtcsfield=Anchor.Value"`
	NotBefore time.Time       `json:"not_before" velo:"gtecsfield=Anchor.Value" validate:"gtecsfield=Anchor.Value"`
}

type TimeStorage struct {
	Values [][]*time.Time `json:"values" velo:"min=1" validate:"min=1"`
}

// Stamp is a named time. Generated code converts it to time.Time, as
// go-playground does for each type that converts to time.Time. Stamp has none
// of the methods of time.Time, so JSON reads it as an object.
type Stamp time.Time

type NamedTimes struct {
	Start Stamp      `json:"start" velo:"required" validate:"required"`
	End   *time.Time `json:"end"`
	Same  Stamp      `json:"same" velo:"eqfield=End" validate:"eqfield=End"`
	Later *Stamp     `json:"later" velo:"omitnil,gtfield=Start" validate:"omitnil,gtfield=Start"`
	Past  Stamp      `json:"past" velo:"omitempty,lt" validate:"omitempty,lt"`
}
