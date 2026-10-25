package main

import (
	"strings"
	"testing"
)

func TestCapturedTime(t *testing.T) {
	stamp := capturedNode{Kind: "time", Type: "time.Time", Literal: "time.Unix(100,2).UTC()"}
	for _, test := range []struct {
		tag, origin       string
		imported, rebased bool
	}{
		{"required", "", true, false},
		{"gt", "2024-01-02T03:04:05.123456789Z", true, true},
		{"gt", "", false, false},
		{"gt=1", "2024-01-02T03:04:05Z", false, false},
	} {
		i := &importer{models: map[string]string{}}
		i.addCaptured(capturedCall{Method: "Var", Tag: test.tag, Value: stamp, TimeOrigin: test.origin})
		r := i.data.Records[0]
		if r.Imported != test.imported || r.ClockRebased != test.rebased || r.Imported && !r.Times || test.rebased && !strings.Contains(r.Value, "replayTime(") {
			t.Fatalf("time capture metadata: %#v", r)
		}
	}
}

func TestCapturedNamedTime(t *testing.T) {
	i := &importer{models: map[string]string{}}
	stamp := capturedNode{Kind: "time", Type: "validator.CustomTime", Named: true, Literal: "time.Unix(100,2).UTC()"}
	i.addCaptured(capturedCall{Method: "Var", Tag: "required", Value: stamp})
	r := i.data.Records[0]
	source := strings.Join(i.definitions, "\n")
	if !r.Imported || !r.Times || r.Value != r.Kind+"(time.Unix(100,2).UTC())" || !strings.Contains(source, "type "+r.Kind+" time.Time") {
		t.Fatalf("named time capture: %#v %s", r, source)
	}
}

func TestClockTimeDetection(t *testing.T) {
	stamp := capturedNode{Kind: "time", Type: "time.Time", Literal: "time.Time{}"}
	for _, test := range []struct {
		node  capturedNode
		tag   string
		clock bool
	}{
		{stamp, "gt", true}, {stamp, "required", false},
		{capturedNode{Kind: "slice", Element: &stamp}, "gt=0", false},
		{capturedNode{Kind: "slice", Element: &stamp}, "dive,gte", true},
		{capturedNode{Kind: "map", Element: &stamp}, "dive,keys,gt=0,endkeys", false},
		{capturedNode{Kind: "map", Element: &stamp}, "dive,keys,gt=0,endkeys,lte", true},
		{capturedNode{Kind: "struct", Fields: []capturedField{{Tag: "lt", Value: stamp}}}, "", true},
		{capturedNode{Kind: "struct", Fields: []capturedField{{Tag: "lt", Value: stamp}}}, "-", false},
	} {
		if got := clockTimeNode(test.node, test.tag); got != test.clock {
			t.Fatalf("clock detection: %s: %t, want %t", test.tag, got, test.clock)
		}
	}
}
