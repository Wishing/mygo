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

func TestIMCursorOffsetWithoutOwnWindow(t *testing.T) {
	in, out, reset, loc := gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc
	origHasWin, origAlloc := gtkWidgetGetHasWindow, gtkWidgetGetAllocation
	t.Cleanup(func() {
		gtkIMContextFocusIn, gtkIMContextFocusOut, gtkIMContextReset, gtkIMContextSetCursorLoc = in, out, reset, loc
		gtkWidgetGetHasWindow, gtkWidgetGetAllocation = origHasWin, origAlloc
	})
	var got gdkRectangle
	gtkIMContextFocusIn = func(ptr) {}
	gtkIMContextFocusOut = func(ptr) {}
	gtkIMContextReset = func(ptr) {}
	gtkIMContextSetCursorLoc = func(_ ptr, r *gdkRectangle) { got = *r }
	gtkWidgetGetAllocation = func(_ ptr, r *gdkRectangle) {
		*r = gdkRectangle{X: 12, Y: 40, Width: 800, Height: 600}
	}

	s, _ := keySurface(t)
	s.area = 0x100
	s.focusIn()
	caret := platform.RectF{X: 20, Y: 10, W: 2, H: 16}

	// GtkGLArea (has_window == false): cursor rect is translated into host GdkWindow coordinates.
	gtkWidgetGetHasWindow = func(ptr) bool { return false }
	s.SetTextInput(platform.TextInputState{Active: true, Caret: caret})
	if want := (gdkRectangle{X: 32, Y: 50, Width: 2, Height: 16}); got != want {
		t.Fatalf("no-window widget cursor rect = %+v, want %+v", got, want)
	}

	// GtkDrawingArea (has_window == true): cursor rect stays in widget-local coordinates.
	gtkWidgetGetHasWindow = func(ptr) bool { return true }
	s.SetTextInput(platform.TextInputState{Active: true, Caret: caret})
	if want := (gdkRectangle{X: 20, Y: 10, Width: 2, Height: 16}); got != want {
		t.Fatalf("own-window widget cursor rect = %+v, want %+v", got, want)
	}
}
