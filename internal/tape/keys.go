package tape

import (
	"fmt"
	"strings"
)

// Named keys, besides single characters and F1 to F12.
var named = map[string]string{
	"space": "Space", "enter": "Enter", "return": "Enter", "escape": "Escape", "esc": "Escape",
	"tab": "Tab", "backspace": "Backspace", "delete": "Delete", "insert": "Insert",
	"home": "Home", "end": "End", "pageup": "PageUp", "pagedown": "PageDown",
	"up": "Up", "down": "Down", "left": "Left", "right": "Right",
	"shift": "Shift", "ctrl": "Ctrl", "control": "Ctrl", "alt": "Alt",
}

// Key turns what a person typed into the one name the rest of playtape uses:
// a name from the table above, F1 to F12, or a single unshifted character.
func Key(v string) (string, error) {
	l := strings.ToLower(v)
	if k, ok := named[l]; ok {
		return k, nil
	}
	if len(l) == 1 && strings.Contains("abcdefghijklmnopqrstuvwxyz0123456789`-=[]\\;',./", l) {
		return l, nil
	}
	for i := 1; i <= 12; i++ {
		if l == fmt.Sprintf("f%d", i) {
			return strings.ToUpper(l), nil
		}
	}
	return "", fmt.Errorf("unknown key %q", v)
}

const plain = "`1234567890-=[]\\;',./"
const shifted = "~!@#$%^&*()_+{}|:\"<>?"

// Stroke returns the US-keyboard key for a character and whether it needs
// Shift.
func Stroke(r rune) (key string, shift bool) {
	switch {
	case r == ' ':
		return "Space", false
	case r >= 'A' && r <= 'Z':
		return string(r + 32), true
	}
	if i := strings.IndexRune(shifted, r); i >= 0 {
		return plain[i : i+1], true
	}
	return string(r), false
}

// Shifted returns the character a key types while Shift is held.
func Shifted(key string) string {
	if len(key) != 1 {
		return key
	}
	if key >= "a" && key <= "z" {
		return strings.ToUpper(key)
	}
	if i := strings.Index(plain, key); i >= 0 {
		return shifted[i : i+1]
	}
	return key
}
