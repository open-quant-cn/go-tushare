package output

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type grid struct {
	tview.TableContentReadOnly
	result
	visible []int
	sortKey int
	reverse bool
	filter  string
}

func (g *grid) GetRowCount() int    { return max(2, len(g.visible)+1) }
func (g *grid) GetColumnCount() int { return len(g.Columns) }

var singleLine = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ")

func (g *grid) GetCell(y, x int) *tview.TableCell {
	if y == 0 {
		return tview.NewTableCell(g.Columns[x].name).SetTextColor(tcell.ColorAqua).SetSelectable(false)
	}
	if len(g.visible) == 0 {
		label := ""
		if x == 0 {
			label = "No rows"
		}
		return tview.NewTableCell(label).SetSelectable(false)
	}
	s := singleLine.Replace(g.stringAt(g.visible[y-1], x))
	cell := tview.NewTableCell(tview.Escape(s)).SetMaxWidth(40)
	if g.Columns[x].kind != reflect.String {
		cell.SetAlign(tview.AlignRight)
	}
	return cell
}

func (g *grid) refresh() {
	g.visible = g.visible[:0]
	needle := strings.ToLower(g.filter)
	for i := range g.rows.Len() {
		for j := range g.Columns {
			if needle == "" || strings.Contains(strings.ToLower(g.stringAt(i, j)), needle) {
				g.visible = append(g.visible, i)
				break
			}
		}
	}
	if g.sortKey < 0 {
		return
	}
	slices.SortStableFunc(g.visible, func(i, j int) int {
		if g.reverse {
			i, j = j, i
		}
		a, b := g.value(i, g.sortKey), g.value(j, g.sortKey)
		switch a.Kind() {
		case reflect.Int:
			return cmp.Compare(a.Int(), b.Int())
		case reflect.Float64:
			return cmp.Compare(a.Float(), b.Float())
		default:
			return strings.Compare(a.String(), b.String())
		}
	})
}

func browse(ctx context.Context, api string, r result, screen tcell.Screen) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	app := tview.NewApplication()
	if screen != nil {
		app.SetScreen(screen)
	}
	g := &grid{result: r, sortKey: -1}
	top := tview.NewTextView().SetTextColor(tcell.ColorAqua)
	keys := tview.NewTextView().SetText(" q quit   / search   s sort   Enter details   g/G first/last   arrows move   PgUp/PgDn page")
	list := tview.NewTable().SetContent(g).SetSelectable(true, true).SetFixed(1, 0)
	list.SetSelectedStyle(tcell.StyleDefault.Background(tcell.ColorTeal).Foreground(tcell.ColorWhite))
	layout := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(top, 1, 0, false).AddItem(list, 0, 1, true).AddItem(keys, 1, 0, false)
	refresh := func() {
		g.refresh()
		title := fmt.Sprintf(" %s   %d/%d rows", api, len(g.visible), r.rows.Len())
		if g.filter != "" {
			title += "   / " + g.filter
		}
		if g.sortKey >= 0 {
			arrow := " ↑"
			if g.reverse {
				arrow = " ↓"
			}
			title += "   " + g.Columns[g.sortKey].name + arrow
		}
		top.SetText(title)
		list.SetOffset(0, 0)
	}
	refresh()
	list.Select(1, 0)
	search := tview.NewInputField().SetLabel(" Search: ")
	search.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			g.filter = search.GetText()
			refresh()
			list.Select(1, 0)
		}
		layout.RemoveItem(search).AddItem(keys, 1, 0, false)
		app.SetFocus(list)
	})
	list.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		y, x := list.GetSelection()
		if ev.Key() == tcell.KeyEnter && y > 0 && y <= len(g.visible) {
			var details strings.Builder
			details.WriteString("Esc to return\n\n")
			for j, col := range r.Columns {
				fmt.Fprintf(&details, "%s   %s\n", col.name, r.stringAt(g.visible[y-1], j))
			}
			view := tview.NewTextView().SetText(details.String()).SetWrap(true)
			view.SetDoneFunc(func(k tcell.Key) { app.SetRoot(layout, true).SetFocus(list) })
			app.SetRoot(view, true).SetFocus(view)
			return nil
		}
		if ev.Key() != tcell.KeyRune {
			return ev
		}
		switch ev.Rune() {
		case 'q':
			app.Stop()
		case '/':
			layout.RemoveItem(keys).AddItem(search, 1, 0, false)
			search.SetText(g.filter)
			app.SetFocus(search)
		case 's':
			if x >= 0 && x < len(r.Columns) {
				g.reverse = g.sortKey == x && !g.reverse
				g.sortKey = x
				refresh()
			}
		case 'g', 'G':
			if len(g.visible) > 0 {
				target := 1
				if ev.Rune() == 'G' {
					target = len(g.visible)
				}
				list.Select(target, x)
			}
		default:
			return ev
		}
		return nil
	})
	app.SetRoot(layout, true).SetFocus(list)
	// Install cancellation only after tview has initialized its terminal.
	var stop func() bool
	app.SetBeforeDrawFunc(func(s tcell.Screen) bool {
		if stop == nil {
			stop = context.AfterFunc(ctx, app.Stop)
		}
		width, _ := s.Size()
		fixed := 0
		if width >= 64 && len(r.Columns) > 1 {
			fixed = 1
		}
		list.SetFixed(1, fixed)
		return false
	})
	err := app.Run()
	if stop != nil {
		stop()
	}
	return err
}
