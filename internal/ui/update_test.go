package ui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/rohansharmasitoula/cutie/internal/config"
)

func TestCopyUpdateFromEveryPlaceItShows(t *testing.T) {
	for _, c := range []struct {
		release bool
		want    string
	}{
		{false, "go install github.com/rohansharmasitoula/cutie@latest"},
		{true, "https://github.com/rohansharmasitoula/cutie/releases/latest"},
	} {
		m := taskModel(t, config.Config{Version: "v0.5.0", ReleaseBuild: c.release}, tabMine)
		m.width, m.height = 140, 40
		var copied []string
		m.be = copyBackend{m.be, &copied}
		if press(t, m, "c"); len(copied) != 0 {
			t.Fatalf("copied %q with no newer release", copied)
		}
		next, _ := m.Update(releaseMsg{"v0.6.0"})
		m = next.(model)
		// click presses the screen row that shows text.
		click := func(m model, text string) {
			t.Helper()
			rows := strings.Split(ansi.Strip(m.View()), "\n")
			y := slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, text) })
			if y < 0 {
				t.Fatalf("%q is not on screen:\n%s", text, strings.Join(rows, "\n"))
			}
			m.Update(tea.MouseMsg{X: 3, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		}
		press(t, m, "c")
		press(t, m, "H", "c")
		press(t, m, "H", "enter")
		click(m, "click to copy")
		help, _ := press(t, m, "?")
		click(help, "or a click copies")
		m.status = "" // the footer shows the same text
		history, _ := press(t, m, "H")
		click(history, "cutie v0.6.0 is out")
		if want := slices.Repeat([]string{c.want}, 6); !slices.Equal(copied, want) {
			t.Errorf("release build %v: copied %q, want %q", c.release, copied, want)
		}
	}
}

func TestNewerRelease(t *testing.T) {
	cases := []struct {
		current, tag string
		want         bool
	}{
		{"0.1.3", "v0.2.0", true},                                       // release binary: GoReleaser drops the v
		{"v0.2.0", "v0.2.0", false},                                     // up to date
		{"v0.3.0", "v0.2.0", false},                                     // ahead of the latest release
		{"v0.2.1-0.20261121090000-abcdef123456+dirty", "v0.2.0", false}, // built from main after v0.2.0
		{"v0.1.4-0.20261120111900-477cb511ca0e", "v0.2.0", true},        // built from main before v0.2.0
		{"(devel)", "v0.2.0", false},                                    // no version to compare
		{"v0.2.0", "", false},                                           // no release found
	}
	for _, c := range cases {
		if got := newerRelease(c.current, c.tag); got != c.want {
			t.Errorf("newerRelease(%q, %q) = %v, want %v", c.current, c.tag, got, c.want)
		}
	}
}
