package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
)

// tableHeaderHeight is the number of lines the table header takes: the
// title row plus its bottom border. table.SetHeight counts these lines.
const tableHeaderHeight = 2

// MaxHeightMsg tells a table how many lines it can take, header included.
type MaxHeightMsg int

// Table is as tall as its rows, up to the height set by MaxHeightMsg. Past
// that it scrolls: a selectable table follows the selected row, any other
// table moves one line per key press.
type Table struct {
	table.Model
	rows      []table.Row
	top       int // first visible row, when not selectable
	maxHeight int // 0 until the window size is known
}

// NewTable builds a table that only displays its rows.
func NewTable(columns []table.Column, styles Styles) Table {
	return newTable(columns, styles.Table)
}

// NewSelectableTable builds a table with a highlighted row the user can move.
func NewSelectableTable(columns []table.Column, styles Styles) Table {
	t := newTable(columns, styles.SelectableTable)
	t.Focus()
	return t
}

// newTable builds a table as wide as its columns. A table with no width
// renders no rows.
func newTable(columns []table.Column, styles table.Styles) Table {
	width := 0
	for _, c := range columns {
		width += c.Width + styles.Cell.GetHorizontalFrameSize()
	}

	return Table{Model: table.New(
		table.WithColumns(columns),
		table.WithStyles(styles),
		table.WithWidth(width),
	)}
}

// SetRows replaces the rows and resizes the table to fit them.
func (t *Table) SetRows(rows []table.Row) {
	t.rows = rows
	t.top = 0
	t.layout()
}

func (t Table) Update(msg tea.Msg) (Table, tea.Cmd) {
	if msg, ok := msg.(MaxHeightMsg); ok {
		if int(msg) != t.maxHeight {
			t.maxHeight = int(msg)
			t.layout()
		}
		return t, nil
	}

	if !t.Focused() {
		if msg, ok := msg.(tea.KeyPressMsg); ok {
			t.scroll(msg)
		}
		return t, nil
	}

	var cmd tea.Cmd
	t.Model, cmd = t.Model.Update(msg)
	return t, cmd
}

func (t *Table) scroll(msg tea.KeyPressMsg) {
	page := t.visibleRows()
	switch {
	case key.Matches(msg, t.KeyMap.LineUp):
		t.top--
	case key.Matches(msg, t.KeyMap.LineDown):
		t.top++
	case key.Matches(msg, t.KeyMap.PageUp):
		t.top -= page
	case key.Matches(msg, t.KeyMap.PageDown):
		t.top += page
	case key.Matches(msg, t.KeyMap.HalfPageUp):
		t.top -= page / 2
	case key.Matches(msg, t.KeyMap.HalfPageDown):
		t.top += page / 2
	case key.Matches(msg, t.KeyMap.GotoTop):
		t.top = 0
	case key.Matches(msg, t.KeyMap.GotoBottom):
		t.top = len(t.rows)
	default:
		return
	}
	t.layout()
}

// visibleRows is the number of rows that fit, always at least one unless the
// table is empty.
func (t *Table) visibleRows() int {
	if t.maxHeight == 0 {
		return len(t.rows)
	}
	return min(len(t.rows), max(t.maxHeight-tableHeaderHeight, 1))
}

func (t *Table) layout() {
	visible := t.visibleRows()
	t.SetHeight(visible + tableHeaderHeight)

	if t.Focused() {
		t.Model.SetRows(t.rows)
		// Scrolls the selected row back into view after a height change.
		t.SetCursor(t.Cursor())
		return
	}

	// The inner table can only scroll by moving its cursor, which is
	// invisible here, so it is given just the rows to show.
	t.top = max(0, min(t.top, len(t.rows)-visible))
	t.Model.SetRows(t.rows[t.top : t.top+visible])
}
