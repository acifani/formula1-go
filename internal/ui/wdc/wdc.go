package wdc

import (
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/acifani/formula1-go/internal/ui"
	"github.com/acifani/formula1-go/internal/ui/driver"
	"github.com/acifani/formula1-go/internal/ui/page"
	"github.com/acifani/formula1-go/pkg/api"
)

type model struct {
	data   *api.DriverStandingsTable
	table  table.Model
	styles ui.Styles
	err    error
}

type fetchDone struct {
	err  error
	data *api.DriverStandingsTable
}

func New(styles ui.Styles) page.Model {
	columns := []table.Column{
		{Title: "#", Width: 4},
		{Title: "Driver", Width: 25},
		{Title: "Team", Width: 20},
		{Title: "Pts", Width: 4},
		{Title: "Wins", Width: 4},
	}
	t := ui.NewTable(columns, styles.SelectableTable)

	return &model{table: t, styles: styles}
}

func (m model) GetPageTitle() string {
	return "Driver Standings"
}

func (m model) Init() tea.Cmd {
	return fetchStandings
}

func (m model) Update(msg tea.Msg) (page.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			if m.data != nil && len(m.data.StandingsLists) > 0 {
				standings := m.data.StandingsLists[0].DriverStandings
				if idx := m.table.Cursor(); idx >= 0 && idx < len(standings) {
					return m, driver.LoadResults(m.data.Season, standings[idx].Driver.DriverID)
				}
			}
		}
	case fetchDone:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.data = msg.data
			rows := generateRows(msg.data)
			m.table.SetHeight(len(rows) + ui.TableHeaderHeight)
			m.table.SetRows(rows)
			m.table.Focus()
		}
	}

	m.table, cmd = m.table.Update(msg)

	return m, cmd
}

func (m model) View() string {
	if m.err != nil {
		return m.styles.Paragraph.Render(m.err.Error())
	}

	return m.table.View()
}

func fetchStandings() tea.Msg {
	standings, err := api.GetCurrentDriverStandings()
	return fetchDone{data: standings, err: err}
}

func generateRows(standings *api.DriverStandingsTable) []table.Row {
	if len(standings.StandingsLists) == 0 {
		return nil
	}

	rows := make([]table.Row, len(standings.StandingsLists[0].DriverStandings))
	for i, standing := range standings.StandingsLists[0].DriverStandings {
		team := ""
		if n := len(standing.Constructors); n > 0 {
			team = standing.Constructors[n-1].Name
		}
		rows[i] = table.Row{
			standing.PositionText,
			standing.Driver.PermanentNumber + " " + standing.Driver.GivenName + " " + standing.Driver.FamilyName,
			team,
			standing.Points,
			standing.Wins,
		}
	}
	return rows
}
