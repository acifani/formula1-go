package season

import (
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/acifani/formula1-go/internal/ui"
	"github.com/acifani/formula1-go/internal/ui/page"
	"github.com/acifani/formula1-go/internal/ui/quali"
	"github.com/acifani/formula1-go/internal/ui/results"
	"github.com/acifani/formula1-go/pkg/api"
)

type model struct {
	year   string
	table  table.Model
	styles ui.Styles
	err    error
}

type fetchDone struct {
	err  error
	data *api.ScheduleTable
}

func New(styles ui.Styles) page.Model {
	columns := []table.Column{
		{Title: "#", Width: 2},
		{Title: "Race", Width: 25},
		{Title: "Circuit", Width: 25},
		{Title: "FP1 Time", Width: 20},
		{Title: "FP2 Time", Width: 20},
		{Title: "FP3 Time", Width: 20},
		{Title: "Quali Time", Width: 20},
		{Title: "Race Time", Width: 20},
	}
	t := ui.NewTable(columns, styles.SelectableTable)

	return &model{table: t, styles: styles}
}

func (m model) GetPageTitle() string {
	return "Season Schedule"
}

func (m model) Init() tea.Cmd {
	return fetchSchedule
}

func (m model) Update(msg tea.Msg) (page.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			row := m.table.SelectedRow()
			if len(row) == 0 {
				return m, nil
			}
			return m, results.LoadResults(m.year, row[0])
		case "q":
			row := m.table.SelectedRow()
			if len(row) == 0 {
				return m, nil
			}
			return m, quali.LoadResults(m.year, row[0])
		}

	case fetchDone:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.year = msg.data.Season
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

func fetchSchedule() tea.Msg {
	schedule, err := api.GetCurrentSeasonSchedule()
	return fetchDone{data: schedule, err: err}
}

func generateRows(schedule *api.ScheduleTable) []table.Row {
	rows := make([]table.Row, len(schedule.Races))
	for i, race := range schedule.Races {
		rows[i] = table.Row{
			race.Round,
			race.RaceName,
			race.Circuit.Location.Locality + ", " + race.Circuit.Location.Country,
			formatDate(race.FirstPractice.Date, race.FirstPractice.Time),
			formatDate(race.SecondPractice.Date, race.SecondPractice.Time),
			formatDate(race.ThirdPractice.Date, race.ThirdPractice.Time),
			formatDate(race.Qualifying.Date, race.Qualifying.Time),
			formatDate(race.Date, race.Time),
		}
	}
	return rows
}

// formatDate returns an empty string for a session the weekend does not have,
// such as FP2 and FP3 on sprint weekends, and the date alone when the time is
// not known.
func formatDate(datePart, timePart string) string {
	if datePart == "" {
		return ""
	}

	d, _ := time.Parse("2006-01-02", datePart)
	if timePart == "" {
		return d.Format("_2 Jan 06")
	}
	t, _ := time.Parse("15:04:05Z", timePart)

	return d.Format("_2 Jan 06") + " " + t.Format("15:04")
}
