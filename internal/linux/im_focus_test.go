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

func TestIMFocusBeforeCursorLocation(t *testing.T) {
	in, out, reset, loc := gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc
	t.Cleanup(func() {
		gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc = in, out, reset, loc
	})
	var calls []string
	gtkIMContextFocusIn = func(ptr) { calls = append(calls, "in") }
	gtkIMContextFocusOut = func(ptr) { calls = append(calls, "out") }
	gtkIMContextReset = func(ptr) { calls = append(calls, "reset") }
	gtkIMContextSetCursorLoc = func(ptr, *gdkRectangle) { calls = append(calls, "loc") }

	s, _ := keySurface(t)
	caret := platform.RectF{X: 10, Y: 20, W: 2, H: 16}

	// Surface does not have keyboard focus yet: neither focus_in nor cursor location should fire.
	s.SetTextInput(platform.TextInputState{Active: true, Caret: caret})
	if len(calls) != 0 {
		t.Fatalf("unfocused surface got %v, want empty", calls)
	}

	// Reset state and gain keyboard focus first, then focus text input.
	s.SetTextInput(platform.TextInputState{})
	calls = nil
	s.focusIn()
	s.SetTextInput(platform.TextInputState{Active: true, Caret: caret})
	want := []string{"in", "loc"}
	if !slices.Equal(calls, want) {
		t.Fatalf("focus text input got %v, want %v", calls, want)
	}

	// Turning off input methods should reset and focus_out without updating cursor location.
	calls = nil
	s.SetTextInput(platform.TextInputState{Active: true, NoInputMethod: true, Caret: caret})
	want = []string{"reset", "out"}
	if !slices.Equal(calls, want) {
		t.Fatalf("NoInputMethod got %v, want %v", calls, want)
	}
}
