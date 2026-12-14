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

func TestIMCursorRectBounds(t *testing.T) {
	in, out, reset, loc := gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc
	t.Cleanup(func() {
		gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc = in, out, reset, loc
	})
	var got gdkRectangle
	gtkIMContextFocusIn = func(ptr) {}
	gtkIMContextFocusOut = func(ptr) {}
	gtkIMContextReset = func(ptr) {}
	gtkIMContextSetCursorLoc = func(_ ptr, r *gdkRectangle) { got = *r }

	s, _ := keySurface(t)
	s.focusIn()
	for _, tc := range []struct {
		name  string
		caret platform.RectF
		want  gdkRectangle
	}{
		{"normal", platform.RectF{X: 12, Y: 34, W: 2, H: 18.6}, gdkRectangle{X: 12, Y: 34, Width: 2, Height: 19}},
		{"zero size", platform.RectF{X: 5, Y: 6, W: 0, H: 0}, gdkRectangle{X: 5, Y: 6, Width: 1, Height: 1}},
		{"negative coords and size", platform.RectF{X: -10, Y: -20, W: -3, H: -8}, gdkRectangle{X: 0, Y: 0, Width: 1, Height: 1}},
	} {
		s.SetTextInput(platform.TextInputState{Active: true, Caret: tc.caret})
		if got != tc.want {
			t.Errorf("%s: cursor rect = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
