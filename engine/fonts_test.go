package engine

import (
	"errors"
	"os"
	"slices"
	"testing"
	"testing/fstest"
)

func readTestFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestFontCoverage(t *testing.T) {
	for file, want := range map[string]string{
		"../res/ProggyClean.ttf":  "Aéßÿ€?????",
		"../res/Roboto-Light.ttf": "Aéßÿ€—’łЯ?",
	} {
		f, err := decodeFont(readTestFile(t, file))
		if err != nil {
			t.Fatal(err)
		}
		var got []rune
		for _, ch := range "Aéßÿ€—’łЯ界" {
			got = append(got, f.drawable(ch))
		}
		if string(got) != want {
			t.Errorf("%s draws %q, want %q", file, string(got), want)
		}
	}
	if got := editText("", []rune("é—\n\x7f界я"), 9); got != "é—я" {
		t.Errorf("typed text = %q", got)
	}
}

func TestFontWrap(t *testing.T) {
	f, err := decodeFont(readTestFile(t, "../res/ProggyClean.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	const size = 14
	cell := f.Measure("M", size).X()
	for _, c := range []struct {
		text  string
		cells float32
		want  []string
	}{
		{"", 10, []string{""}},
		{"fits here", 10, []string{"fits here"}},
		{"exact fit!", 10, []string{"exact fit!"}},
		{"one two three four", 10, []string{"one two", "three four"}},
		{"one   two", 5, []string{"one", "two"}},
		{"abcdefghijkl mn", 5, []string{"abcde", "fghij", "kl mn"}},
		{"ab cdefghij", 5, []string{"ab", "cdefg", "hij"}},
		{"été déjà vu", 8, []string{"été déjà", "vu"}},
		{"HEAD\n\nA  OK\r\nend", 10, []string{"HEAD", "", "A  OK", "end"}},
		{"  indent stays", 10, []string{"  indent", "stays"}},
		{"trailing  ", 8, []string{"trailing"}},
		{"ab", 0.5, []string{"a", "b"}},
		{"no limit\nhere", 0, []string{"no limit", "here"}},
	} {
		if got := f.Wrap(c.text, size, c.cells*cell); !slices.Equal(got, c.want) {
			t.Errorf("Wrap(%q, %v cells) = %q, want %q", c.text, c.cells, got, c.want)
		}
	}
	ui := &UIContext{font: f}
	if got := ui.Wrap("one two", size, 4*cell); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("UIContext.Wrap = %q", got)
	}
}

func TestWatchFile(t *testing.T) {
	files := fstest.MapFS{"en.json": {Data: []byte("one")}}
	a := NewAssets(files)
	var text string
	apply := func(data []byte) error {
		if string(data) == "bad" {
			return errors.New("bad text")
		}
		text = string(data)
		return nil
	}
	if err := a.WatchFile("missing.json", apply); err == nil {
		t.Fatal("missing file accepted")
	}
	if err := a.WatchFile("en.json", apply); err != nil || text != "one" || len(a.watches) != 0 {
		t.Fatalf("load without watching: %v, text %q, %d watches", err, text, len(a.watches))
	}
	a.edits = files
	if err := a.WatchFile("en.json", apply); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ data, want string }{{"two", "two"}, {"bad", "two"}, {"three", "three"}} {
		files["en.json"].Data = []byte(step.data)
		a.reloadAssets()
		if text != step.want {
			t.Fatalf("after saving %q text = %q, want %q", step.data, text, step.want)
		}
	}
	files["en.json"].Data = []byte("bad")
	if err := NewAssets(files).WatchFile("en.json", apply); err == nil {
		t.Fatal("invalid initial file accepted")
	}
}
