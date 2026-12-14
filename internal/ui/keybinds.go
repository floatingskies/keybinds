package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/floatingskies/arch-ops-keybinds/internal/sys"
)

type bindsLoadedMsg struct {
	binds []sys.Bind
	err   error
}

type bindDispatchedMsg struct {
	combo string
	out   string
	err   error
}

type keybindsView struct {
	app *App

	all      []sys.Bind
	filtered []sys.Bind
	table    table.Model
	filter   filter

	loading  bool
	err      string
	colWidth int
}

func newKeybindsView(a *App) keybindsView {
	t := table.New(table.WithStyles(a.th.TableStyles()), table.WithFocused(true))
	return keybindsView{
		app:    a,
		table:  t,
		filter: newFilter("modifier, key, dispatcher"),
	}
}

func (t *keybindsView) Init() tea.Cmd {
	return t.load()
}

func (t *keybindsView) load() tea.Cmd {
	t.loading = true
	return func() tea.Msg {
		binds, err := sys.LoadBinds()
		return bindsLoadedMsg{binds: binds, err: err}
	}
}

func (t *keybindsView) handleMsg(msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case bindsLoadedMsg:
		t.loading = false
		if m.err != nil {
			t.err = m.err.Error()
			t.all = nil
			t.applyFilter()
			return nil
		}
		t.err = ""
		t.all = m.binds
		t.applyFilter()
		callbacks := 0
		for _, bind := range m.binds {
			if !bind.Executable {
				callbacks++
			}
		}
		if callbacks > 0 {
			return t.app.setStatus(fmt.Sprintf("%d of %d binds are Hyprland callbacks and cannot be replayed here", callbacks, len(m.binds)), false)
		}
		return nil

	case bindDispatchedMsg:
		if m.err != nil {
			return t.app.setStatus(fmt.Sprintf("%s: %v", m.combo, m.err), true)
		}
		out := strings.TrimSpace(m.out)
		if out == "" {
			out = "sent"
		}
		return t.app.setStatus(fmt.Sprintf("%s → %s", m.combo, sys.FirstLine(out)), false)
	}
	return nil
}

func (t *keybindsView) applyFilter() {
	prev := ""
	if bind, ok := t.selected(); ok {
		prev = bind.Combo() + "|" + bind.Dispatcher
	}

	t.filtered = t.filtered[:0]
	for _, bind := range t.all {
		if t.filter.matches(bind.Mods, bind.Key, bind.Dispatcher, bind.Arg, bind.Description, bind.Submap) {
			t.filtered = append(t.filtered, bind)
		}
	}

	rows := make([]table.Row, 0, len(t.filtered))
	for _, bind := range t.filtered {
		dispatcher := bind.Dispatcher
		if dispatcher == "" {
			dispatcher = "callback"
		}
		rows = append(rows, table.Row{bind.Mods, bind.Key, dispatcher, bind.Action()})
	}
	t.table.SetRows(rows)

	if prev != "" {
		for i, bind := range t.filtered {
			if bind.Combo()+"|"+bind.Dispatcher == prev {
				t.table.SetCursor(i)
				return
			}
		}
	}
	t.table.SetCursor(0)
}

func (t *keybindsView) key(key tea.KeyMsg) tea.Cmd {
	if cmd, handled := t.filter.key(key, t.applyFilter); handled {
		return cmd
	}
	if moveTable(&t.table, key.String()) {
		return nil
	}

	switch key.String() {
	case "/":
		return t.filter.open()
	case "esc":
		if t.filter.clearIfSet() {
			t.applyFilter()
		}
		return nil
	case "R", "ctrl+r":
		return t.load()
	case "enter":
		return t.dispatch()
	}
	return nil
}

func (t *keybindsView) dispatch() tea.Cmd {
	bind, ok := t.selected()
	if !ok {
		return t.app.setStatus("no keybind selected", true)
	}
	if !bind.Executable {
		return t.app.setStatus("this bind is a Hyprland callback; it cannot be replayed with hyprctl dispatch", true)
	}
	combo := bind.Combo()
	return func() tea.Msg {
		out, err := sys.DispatchBind(bind)
		return bindDispatchedMsg{combo: combo, out: out, err: err}
	}
}

func (t *keybindsView) selected() (sys.Bind, bool) {
	idx := t.table.Cursor()
	if idx < 0 || idx >= len(t.filtered) {
		return sys.Bind{}, false
	}
	return t.filtered[idx], true
}

func (t *keybindsView) View(w, h int) string {
	title := fmt.Sprintf("Keybinds · %d/%d", len(t.filtered), len(t.all))
	focused := !t.filter.on
	innerW, innerH := w-2, h-2
	if innerW < 10 || innerH < 4 {
		return t.app.th.Panel(w, h, title, focused, "")
	}

	lines := make([]string, 0, 1)
	if t.filter.visible() {
		lines = append(lines, fit(t.filter.view(innerW), innerW))
	}
	tableH := max(2, innerH-len(lines))

	rowW := innerW - 8 // four columns, 1 cell of padding per side
	modsW := min(22, max(10, rowW*22/100))
	keyW := min(13, max(6, rowW*11/100))
	dispW := min(20, max(9, rowW*20/100))
	actionW := max(14, rowW-modsW-keyW-dispW)
	if modsW+keyW+dispW+actionW != t.colWidth {
		t.colWidth = modsW + keyW + dispW + actionW
		t.table.SetColumns([]table.Column{
			{Title: "MODIFIERS", Width: modsW},
			{Title: "KEY", Width: keyW},
			{Title: "DISPATCHER", Width: dispW},
			{Title: "ARGUMENT / DESCRIPTION", Width: actionW},
		})
	}
	t.table.SetWidth(innerW)
	t.table.SetHeight(tableH)

	var body string
	switch {
	case t.err != "":
		body = fit(t.app.th.Danger.Render(wrapText(t.err, innerW)), innerW) + "\n\n" +
			fit(t.app.th.Muted.Render("arch-ops reads binds with: hyprctl binds -j"), innerW) + "\n" +
			fit(t.app.th.Muted.Render("Press R to try again."), innerW)
	case t.loading && len(t.all) == 0:
		body = fit(t.app.th.Muted.Render("reading Hyprland binds…"), innerW)
	case len(t.filtered) == 0:
		body = fit(t.app.th.Muted.Render("no keybind matches "+t.filter.text()), innerW)
	default:
		body = strings.Join(lines, "\n")
		if body != "" {
			body += "\n"
		}
		body += t.table.View()
	}

	return t.app.th.Panel(w, h, title, focused, body)
}
