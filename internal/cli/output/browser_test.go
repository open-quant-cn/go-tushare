package output

import (
	"bytes"
	"context"
	"encoding/csv"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type quote struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
	Notes string  `json:"notes"`
}

func TestProjection(t *testing.T) {
	cols := ColumnsOf(reflect.TypeFor[quote]())
	selected, err := cols.Select("notes, price")
	if err != nil {
		t.Fatal(err)
	}
	note := "中文, embedded \"quote\"\nmore"
	for _, mode := range []string{"csv", "table", "json"} {
		var buf bytes.Buffer
		if err := selected.Render(t.Context(), &buf, mode, "sample", []*quote{{"omit", 123, note}}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(buf.String(), "omit") || !strings.Contains(buf.String(), "123") {
			t.Error(buf.String())
		}
		if mode == "csv" {
			records, err := csv.NewReader(&buf).ReadAll()
			if err != nil || records[1][0] != note || records[0][1] != "price" {
				t.Error(err, records)
			}
		}
		buf.Reset()
		if err := selected.Render(t.Context(), &buf, mode, "sample", []*quote{}); err != nil {
			t.Fatal(err)
		}
		switch mode {
		case "csv":
			if buf.String() != "notes,price\n" {
				t.Error(buf.String())
			}
		case "json":
			if buf.String() != "[]\n" {
				t.Error(buf.String())
			}
		case "table":
			if !strings.Contains(buf.String(), "0 rows") || !strings.Contains(buf.String(), "notes") {
				t.Error(buf.String())
			}
		}
	}
}

// Snapshot the screen on the drawing goroutine so tests never race the renderer.
type display struct {
	tcell.SimulationScreen
	frames chan string
}

func (d *display) Show() {
	d.SimulationScreen.Show()
	cells, width, _ := d.GetContents()
	var frame strings.Builder
	for i, c := range cells {
		if i%width == 0 {
			frame.WriteByte('\n')
		}
		frame.WriteString(string(c.Runes))
	}
	select {
	case d.frames <- frame.String():
	default:
	}
}

func TestBrowser(t *testing.T) {
	for _, empty := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		screen := &display{tcell.NewSimulationScreen("UTF-8"), make(chan string, 64)}
		rows := []*quote{{"甲", 100, "alpha"}, {"乙", 9, "beta"}}
		if empty {
			rows = nil
		}
		r := result{ColumnsOf(reflect.TypeFor[quote]()), reflect.ValueOf(rows)}
		done := make(chan error, 1)
		go func() { done <- browse(ctx, "sample", r, screen) }()
		wait := func(s string) string {
			t.Helper()
			timeout := time.After(3 * time.Second)
			var frame string
			for {
				select {
				case frame = <-screen.frames:
					if strings.Contains(frame, s) {
						return frame
					}
				case <-timeout:
					t.Fatalf("waiting for %q, last screen:\n%s", s, frame)
				case err := <-done:
					t.Fatalf("unexpected exit %v", err)
				}
			}
		}
		key := func(k tcell.Key) { screen.InjectKey(k, 0, tcell.ModNone) }
		typeText := func(s string) {
			for _, r := range s {
				screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
			}
		}
		if empty {
			wait("No rows")
			cancel()
		} else {
			wait("alpha")
			key(tcell.KeyRight)
			typeText("s")
			frame := wait("price ↑")
			if strings.Index(frame, "beta") > strings.Index(frame, "alpha") {
				t.Error("sorted by text")
			}
			typeText("/alpha")
			key(tcell.KeyEnter)
			wait("1/2 rows")
			key(tcell.KeyEnter)
			wait("Esc to return")
			key(tcell.KeyEscape)
			wait("1/2 rows")
			typeText("/")
			key(tcell.KeyCtrlU)
			key(tcell.KeyEnter)
			wait("2/2 rows")
			screen.SetSize(24, 8)
			screen.PostEvent(tcell.NewEventResize(24, 8))
			typeText("Ggq")
		}
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("terminal did not close")
		}
	}
}
