package kit

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeStrict(t *testing.T) {
	var v struct {
		A int `json:"a"`
	}
	for _, bad := range []string{`{"a":1,"b":2}`, `{"a":1} {"a":2}`, `{"a":"x"}`, `[`, strings.Repeat(" ", MaxSave+1)} {
		if err := Decode([]byte(bad), &v); err == nil {
			t.Errorf("accepted %.30q", bad)
		}
	}
	if err := Decode([]byte(` {"a":7} `), &v); err != nil || v.A != 7 {
		t.Fatalf("good input: %v %v", v, err)
	}
	if err := Decode(nil, &v); err != nil {
		t.Fatalf("empty input means defaults: %v", err)
	}
}

// A load error meant for the player (pack T8): only Notice makes one. Errorf with the same words, an error that
// wraps a notice, and an empty text are broken saves.
func TestNotice(t *testing.T) {
	const words = "This quiz was made with older questions. A new one starts."
	if text, ok := NoticeText(Notice(words)); !ok || text != words {
		t.Fatalf("Notice: %q %v", text, ok)
	}
	if Notice(words).Error() != words {
		t.Fatal("a notice's error text is not its words")
	}
	for name, err := range map[string]error{
		"Errorf":      Errorf(words),
		"errors.New":  errors.New(words),
		"wrapped":     Errorf("bad save: %w", Notice(words)),
		"joined":      errors.Join(Notice(words)),
		"empty words": Notice(""),
		"no error":    nil,
	} {
		if _, ok := NoticeText(err); ok {
			t.Errorf("%s: taken as a notice for the player", name)
		}
	}
}
