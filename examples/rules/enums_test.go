package rules

import "testing"

func TestEnumSwitch(t *testing.T) {
	valid := func() *EnumForms {
		return &EnumForms{Repeated: "a", Excluded: "z", Spaced: "a b", Level: 255}
	}
	if err := valid().Validate(); err != nil {
		t.Fatal(err)
	}
	small := int8(-128)
	other := int8(5)
	for _, c := range []struct {
		name  string
		edit  func(*EnumForms)
		valid bool
	}{
		{"repeated last", func(v *EnumForms) { v.Repeated = "h" }, true},
		{"repeated other", func(v *EnumForms) { v.Repeated = "i" }, false},
		{"repeated empty", func(v *EnumForms) { v.Repeated = "" }, false},
		{"excluded", func(v *EnumForms) { v.Excluded = "c" }, false},
		{"spaced part", func(v *EnumForms) { v.Spaced = "a" }, false},
		{"small", func(v *EnumForms) { v.Small = &small }, true},
		{"small other", func(v *EnumForms) { v.Small = &other }, false},
		{"level other", func(v *EnumForms) { v.Level = 8 }, false},
	} {
		v := valid()
		c.edit(v)
		if v.IsValid() != c.valid || (v.Validate() == nil) != c.valid || (len(v.ValidateAll()) == 0) != c.valid {
			t.Errorf("%s: IsValid %v, Validate %v, ValidateAll %v", c.name, v.IsValid(), v.Validate(), v.ValidateAll())
		}
	}
}
