package program

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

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

	return tea.Batch(tea.RequestBackgroundColor, m.getCurrentPageModel().Init())
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.help.SetWidth(msg.Width)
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
		cmds = append(cmds, m.getCurrentPageModel().Init())
	case driver.BackMsg:
		m.currentPage = PageResults
	}

	currentPageModel := m.getCurrentPageModel()
	if currentPageModel != nil {
		newPageModel, cmd := currentPageModel.Update(msg)
		m.updateCurrentPageModel(newPageModel)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	currentPageModel := m.getCurrentPageModel()
	currentPageView := ""
	if currentPageModel != nil {
		currentPageView = currentPageModel.View()
	}

	helpView := m.help.View(m.keys)

	pageTitle := "formula1-go"
	if currentPageModel != nil {
		pageTitle = currentPageModel.GetPageTitle()
	}
	return tea.NewView(m.styles.Title.Render(pageTitle) +
		m.styles.Base.Render(currentPageView) +
		m.styles.Footer.Render(helpView))
}

// switchPage does not forward the key that triggered it: the new page's
// table would read it as a movement key before its rows are loaded.
func (m *model) switchPage(p Page) (tea.Model, tea.Cmd) {
	m.currentPage = p
	return m, m.getCurrentPageModel().Init()
}

func (m *model) getCurrentPageModel() page.Model {
	return m.pageModels[m.currentPage]
}

func (m model) updateCurrentPageModel(newModel page.Model) {
	m.pageModels[m.currentPage] = newModel
}
