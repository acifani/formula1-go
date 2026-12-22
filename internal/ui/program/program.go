package program

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/acifani/formula1-go/internal/ui"
	"github.com/acifani/formula1-go/internal/ui/driver"
	"github.com/acifani/formula1-go/internal/ui/page"
	"github.com/acifani/formula1-go/internal/ui/quali"
	"github.com/acifani/formula1-go/internal/ui/results"
	"github.com/acifani/formula1-go/internal/ui/season"
	"github.com/acifani/formula1-go/internal/ui/wcc"
	"github.com/acifani/formula1-go/internal/ui/wdc"
)

const (
	PageResults = iota
	PageWCC     = iota
	PageWDC     = iota
	PageSeason  = iota
	PageQuali   = iota
	PageDriver  = iota
)

type Page = int8

type model struct {
	currentPage Page
	pageModels  map[Page]page.Model
	help        help.Model
	keys        keyMap
	styles      ui.Styles
	height      int // window height, 0 until it is known
	lastRequest int // number of the newest page command
}

// reply is what a page command returned, with the number request gave it.
type reply struct {
	id  int
	msg tea.Msg
}

func New(styles ui.Styles, initialPage Page) *tea.Program {
	return tea.NewProgram(newModel(styles, initialPage))
}

func newModel(styles ui.Styles, initialPage Page) *model {
	return &model{
		currentPage: initialPage,
		help:        help.New(),
		keys:        keys,
		styles:      styles,
	}
}

func (m *model) Init() tea.Cmd {
	m.pageModels = map[Page]page.Model{
		PageResults: results.New(m.styles),
		PageWCC:     wcc.New(m.styles),
		PageWDC:     wdc.New(m.styles),
		PageSeason:  season.New(m.styles),
		PageQuali:   quali.New(m.styles),
		PageDriver:  driver.New(m.styles),
	}

	return tea.Batch(tea.RequestBackgroundColor, m.request(m.getCurrentPageModel().Init()))
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmds []tea.Cmd
	)

	if r, ok := msg.(reply); ok {
		if r.id != m.lastRequest {
			return m, nil
		}
		msg = r.msg
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.help.SetWidth(msg.Width)
		m.height = msg.Height
	case tea.BackgroundColorMsg:
		m.help.Styles = help.DefaultStyles(msg.IsDark())
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		case key.Matches(msg, m.keys.Quit):
			cmds = append(cmds, tea.Quit)
		case key.Matches(msg, m.keys.WDC):
			return m.switchPage(PageWDC)
		case key.Matches(msg, m.keys.WCC):
			return m.switchPage(PageWCC)
		case key.Matches(msg, m.keys.Season):
			return m.switchPage(PageSeason)
		}
	case results.LoadDone:
		m.currentPage = PageResults
	case quali.LoadDone:
		m.currentPage = PageQuali
	case driver.LoadDone:
		m.currentPage = PageDriver
	case results.BackMsg, quali.BackMsg:
		m.currentPage = PageSeason
		cmds = append(cmds, m.request(m.getCurrentPageModel().Init()))
	case driver.BackMsg:
		m.currentPage = PageResults
	}

	currentPageModel := m.getCurrentPageModel()
	if currentPageModel != nil {
		newPageModel, cmd := currentPageModel.Update(msg)
		m.updateCurrentPageModel(newPageModel)
		cmds = append(cmds, m.request(cmd))
	}
	m.fitCurrentPage()

	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	currentPageModel := m.getCurrentPageModel()
	currentPageView := ""
	if currentPageModel != nil {
		currentPageView = currentPageModel.View()
	}

	return tea.NewView(m.render(currentPageView))
}

// render puts the page title above body and the key help below it.
func (m *model) render(body string) string {
	currentPageModel := m.getCurrentPageModel()
	helpView := m.help.View(m.keys)

	pageTitle := "formula1-go"
	if currentPageModel != nil {
		pageTitle = currentPageModel.GetPageTitle()
	}
	return m.styles.Title.Render(pageTitle) +
		m.styles.Base.Render(body) +
		m.styles.Footer.Render(helpView)
}

// fitCurrentPage gives the page's table the lines left over by the title,
// the border and the key help, so that the view is no taller than the window.
func (m *model) fitCurrentPage() {
	currentPageModel := m.getCurrentPageModel()
	if m.height == 0 || currentPageModel == nil {
		return
	}

	const bodyHeight = 1
	room := m.height - (lipgloss.Height(m.render("")) - bodyHeight)
	newPageModel, _ := currentPageModel.Update(ui.MaxHeightMsg(max(room, 1)))
	m.updateCurrentPageModel(newPageModel)
}

// request numbers a page command so that Update can ignore its result once
// a newer one has been issued. Otherwise a slow response could pull the user
// back to a page they have left. Pages must return plain commands, not
// tea.Batch or tea.Sequence, whose results only Bubble Tea can handle.
func (m *model) request(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}

	m.lastRequest++
	id := m.lastRequest
	return func() tea.Msg {
		return reply{id: id, msg: cmd()}
	}
}

// switchPage does not forward the key that triggered it: the new page's
// table would read it as a movement key before its rows are loaded.
func (m *model) switchPage(p Page) (tea.Model, tea.Cmd) {
	m.currentPage = p
	m.fitCurrentPage()
	return m, m.request(m.getCurrentPageModel().Init())
}

func (m *model) getCurrentPageModel() page.Model {
	return m.pageModels[m.currentPage]
}

func (m model) updateCurrentPageModel(newModel page.Model) {
	m.pageModels[m.currentPage] = newModel
}
