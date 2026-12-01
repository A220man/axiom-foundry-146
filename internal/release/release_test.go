package release

import "testing"

func TestHasMarkerBasic(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want bool
	}{
		{"no marker", "Hello World", false},
		{"marker with empty Chinese", "Hello<!-- lang:zh -->", true},
		{"marker with Chinese content", "Hello<!-- lang:zh -->World", true},
		{"marker at start", "<!-- lang:zh -->Chinese", true},
		{"marker at end", "English<!-- lang:zh -->", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasMarker(tt.doc); got != tt.want {
				t.Errorf("HasMarker(%q) = %v, want %v", tt.doc, got, tt.want)
			}
		})
	}
}

func TestHasMarkerDistinguishesFromHasChinese(t *testing.T) {
	// Marker present but Chinese section empty: HasMarker true, HasChinese false.
	empty := "Hello<!-- lang:zh -->"
	if !HasMarker(empty) {
		t.Error("HasMarker should be true when marker present with empty Chinese")
	}
	if HasChinese(empty) {
		t.Error("HasChinese should be false when Chinese section is empty")
	}

	// No marker at all: both false.
	absent := "Hello World"
	if HasMarker(absent) {
		t.Error("HasMarker should be false when marker absent")
	}
	if HasChinese(absent) {
		t.Error("HasChinese should be false when marker absent")
	}

	// The pair (HasMarker, HasChinese) distinguishes the two cases that
	// HasChinese alone conflates.
	if HasMarker(empty) == HasMarker(absent) {
		t.Error("HasMarker must distinguish marker-present from marker-absent")
	}
}
