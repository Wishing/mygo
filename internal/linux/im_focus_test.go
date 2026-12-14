//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// The input context has the focus only while a text input with input
// methods on is focused in the area that has the keyboard: with none, a
// held key reaches the content as a key held, not as the releases and
// presses a Wayland input method's grab makes of its repeats (#345).
func TestIMFocusFollowsTextInput(t *testing.T) {
	in, out, reset, loc := gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc
	t.Cleanup(func() {
		gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc = in, out, reset, loc
	})
	var calls []string
	gtkIMContextFocusIn = func(ptr) { calls = append(calls, "in") }
	gtkIMContextFocusOut = func(ptr) { calls = append(calls, "out") }
	gtkIMContextReset = func(ptr) { calls = append(calls, "reset") }
	gtkIMContextSetCursorLoc = func(ptr, *gdkRectangle) {}
	s, _ := keySurface(t)
	field := platform.TextInputState{Active: true}
	for _, step := range []struct {
		name string
		do   func()
		want []string
	}{
		{"keyboard, no text input", s.focusIn, nil},
		{"text input focused", func() { s.SetTextInput(field) }, []string{"in"}},
		{"caret moves", func() { s.SetTextInput(field) }, nil},
		{"window loses the keyboard", s.focusOut, []string{"out"}},
		{"window gets it back", s.focusIn, []string{"in"}},
		{"input methods off", func() { s.SetTextInput(platform.TextInputState{Active: true, NoInputMethod: true}) }, []string{"reset", "out"}},
		{"input methods on", func() { s.SetTextInput(field) }, []string{"in"}},
		{"text input left", func() { s.SetTextInput(platform.TextInputState{}) }, []string{"reset", "out"}},
		{"video, keyboard lost", s.focusOut, nil},
		{"video, keyboard back", s.focusIn, nil},
	} {
		calls = nil
		step.do()
		if !slices.Equal(calls, step.want) {
			t.Errorf("%s: input context got %v, want %v", step.name, calls, step.want)
		}
	}
}

func TestIMCursorLocationDeduplicated(t *testing.T) {
	in, out, reset, loc := gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc
	t.Cleanup(func() {
		gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc = in, out, reset, loc
	})
	var locs []gdkRectangle
	gtkIMContextFocusIn = func(ptr) {}
	gtkIMContextFocusOut = func(ptr) {}
	gtkIMContextReset = func(ptr) {}
	gtkIMContextSetCursorLoc = func(_ ptr, r *gdkRectangle) { locs = append(locs, *r) }

	s, _ := keySurface(t)
	s.focusIn()
	c1 := platform.RectF{X: 10, Y: 20, W: 2, H: 16}
	c2 := platform.RectF{X: 30, Y: 20, W: 2, H: 16}

	s.SetTextInput(platform.TextInputState{Active: true, Text: "a", End: 1, Caret: c1})
	s.SetTextInput(platform.TextInputState{Active: true, Text: "ab", End: 2, Caret: c1})
	if len(locs) != 1 {
		t.Fatalf("same caret rect called set_cursor_location %d times, want 1", len(locs))
	}

	s.SetTextInput(platform.TextInputState{Active: true, Text: "abc", End: 3, Caret: c2})
	if len(locs) != 2 {
		t.Fatalf("moved caret rect called set_cursor_location %d times, want 2", len(locs))
	}

	s.SetTextInput(platform.TextInputState{Active: true, NoInputMethod: true, Caret: c1})
	if len(locs) != 2 {
		t.Fatalf("NoInputMethod should not call set_cursor_location, got %d calls", len(locs))
	}

	s.SetTextInput(platform.TextInputState{Active: true, Caret: c2})
	if len(locs) != 3 {
		t.Fatalf("re-entering IM after reset should resend cursor rect, got %d calls", len(locs))
	}

	s.focusOut()
	s.focusIn()
	s.SetTextInput(platform.TextInputState{Active: true, Caret: c2})
	if len(locs) != 4 {
		t.Fatalf("re-focusing should resend cursor rect, got %d calls", len(locs))
	}
}
