package program

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/acifani/formula1-go/internal/ui"
)

// fakeAPI answers requests from the body registered for the end of their
// path. With down set, every request fails.
type fakeAPI struct {
	down     bool
	bodies   map[string]string
	schedule string // the path of this one is just the current season
}

var schedulePath = regexp.MustCompile(`/f1/\d+/$`)

func (f *fakeAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	if f.down {
		return nil, errors.New("offline")
	}
	if schedulePath.MatchString(req.URL.Path) {
		return respond(200, f.schedule), nil
	}
	for suffix, body := range f.bodies {
		if strings.HasSuffix(req.URL.Path, suffix) {
			return respond(200, body), nil
		}
	}
	return respond(404, "{}"), nil
}

func respond(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func raceTable(races ...string) string {
	return `{"MRData":{"RaceTable":{"season":"2026","round":"1","Races":[` + strings.Join(races, ",") + `]}}}`
}

const (
	raceResult = `{"round":"1","raceName":"Australian Grand Prix","Results":[{"number":"63","positionText":"1","Driver":{"driverId":"russell","givenName":"George","familyName":"Russell"},"Constructor":{"name":"Mercedes"}}]}`
	standings  = `{"MRData":{"StandingsTable":{"season":"2026","StandingsLists":[{"DriverStandings":[{"positionText":"1","Driver":{"driverId":"russell","familyName":"Russell"},"Constructors":[{"name":"Mercedes"}]}]}]}}}`
	noRows     = `{"MRData":{"RaceTable":{"season":"2026","Races":[]},"StandingsTable":{"season":"2026","StandingsLists":[]}}}`
)

func schedule(races int) string {
	list := make([]string, races)
	for i := range list {
		list[i] = fmt.Sprintf(`{"round":"%d","raceName":"Race number %d.","date":"2026-03-08","time":"04:00:00Z"}`, i+1, i+1)
	}
	return raceTable(list...)
}

func newAPI(t *testing.T) *fakeAPI {
	api := &fakeAPI{bodies: map[string]string{
		"/last/results/":            raceTable(raceResult),
		"/1/results/":               raceTable(raceResult),
		"/drivers/russell/results/": raceTable(raceResult),
		"/driverstandings/":         standings,
		"/constructorstandings/":    noRows,
	}, schedule: schedule(2)}

	previous := http.DefaultClient.Transport
	http.DefaultClient.Transport = api
	t.Cleanup(func() { http.DefaultClient.Transport = previous })
	return api
}

// start opens page without running its first load, which it returns.
func start(page Page) (*model, tea.Cmd) {
	styles := ui.NewStyles()
	m := newModel(styles, page)
	return m, m.Init()
}

// settle runs cmd and everything that follows from it.
func settle(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			settle(m, c)
		}
		return
	}
	_, next := m.Update(msg)
	settle(m, next)
}

func press(m *model, k rune) tea.Cmd {
	msg := tea.KeyPressMsg{Code: k}
	if k >= ' ' && k < 0x7f {
		msg.Text = string(k)
	}
	_, cmd := m.Update(msg)
	return cmd
}

func view(m *model) string { return m.View().Content }

func expectPage(t *testing.T, m *model, want Page) {
	t.Helper()
	if m.currentPage != want {
		t.Fatalf("on page %d, want %d\n%s", m.currentPage, want, view(m))
	}
}

func expectView(t *testing.T, m *model, want string) {
	t.Helper()
	if !strings.Contains(view(m), want) {
		t.Fatalf("view does not contain %q\n%s", want, view(m))
	}
}

func TestFailedDrillInShowsErrorUntilNextLoad(t *testing.T) {
	for _, k := range []rune{tea.KeyEnter, 'q'} {
		api := newAPI(t)
		api.bodies["/1/qualifying/"] = raceTable(`{"raceName":"Australian Grand Prix","QualifyingResults":[]}`)
		m, cmd := start(PageSeason)
		settle(m, cmd)

		api.down = true
		settle(m, press(m, k))
		expectView(t, m, "offline")

		api.down = false
		settle(m, press(m, tea.KeyEscape))
		expectPage(t, m, PageSeason)
		settle(m, press(m, k))
		expectView(t, m, "Australian Grand Prix")
		if strings.Contains(view(m), "offline") {
			t.Fatalf("error still shown\n%s", view(m))
		}
	}
}

func TestErrorClearsOnReload(t *testing.T) {
	for page, k := range map[Page]rune{PageSeason: 's', PageWDC: 'd', PageWCC: 'c'} {
		api := newAPI(t)
		api.down = true
		m, cmd := start(page)
		settle(m, cmd)
		expectView(t, m, "offline")

		api.down = false
		settle(m, press(m, k))
		if strings.Contains(view(m), "offline") {
			t.Fatalf("error still shown on page %d\n%s", page, view(m))
		}
	}
}

func TestKeysWithoutRowsDoNothing(t *testing.T) {
	for _, page := range []Page{PageResults, PageWDC, PageSeason} {
		api := newAPI(t)
		for suffix := range api.bodies {
			api.bodies[suffix] = noRows
		}
		api.schedule = noRows
		m, cmd := start(page)
		settle(m, press(m, tea.KeyEnter))
		if page == PageSeason {
			settle(m, press(m, 'q'))
		}
		settle(m, cmd)
		settle(m, press(m, tea.KeyUp))
		settle(m, press(m, tea.KeyEnter))
		if page == PageSeason {
			settle(m, press(m, 'q'))
		}
		expectPage(t, m, page)
	}
}

func TestMovementKeyWhileLoadingKeepsSelection(t *testing.T) {
	for _, k := range []rune{tea.KeyUp, tea.KeyDown, 'G'} {
		newAPI(t)
		m, cmd := start(PageSeason)
		settle(m, press(m, k))
		settle(m, cmd)
		settle(m, press(m, tea.KeyEnter))
		expectPage(t, m, PageResults)
	}
}

func TestRaceNotRunYetStaysOnSchedule(t *testing.T) {
	api := newAPI(t)
	api.bodies["/2/results/"] = noRows
	m, cmd := start(PageSeason)
	settle(m, cmd)
	settle(m, press(m, 'j'))
	settle(m, press(m, tea.KeyEnter))
	expectPage(t, m, PageSeason)
}

func TestBackFromDriverLoadsResults(t *testing.T) {
	newAPI(t)
	m, cmd := start(PageWDC)
	settle(m, cmd)
	settle(m, press(m, tea.KeyEnter))
	expectPage(t, m, PageDriver)
	settle(m, press(m, tea.KeyEscape))
	expectPage(t, m, PageResults)
	expectView(t, m, "George Russell")
}

func TestMissingTeamAndResult(t *testing.T) {
	api := newAPI(t)
	api.bodies["/driverstandings/"] = strings.Replace(standings, `{"name":"Mercedes"}`, "", 1)
	api.bodies["/drivers/russell/results/"] = raceTable(raceResult, `{"round":"2","raceName":"Chinese Grand Prix"}`)
	m, cmd := start(PageWDC)
	settle(m, cmd)
	expectView(t, m, "Russell")
	settle(m, press(m, tea.KeyEnter))
	expectPage(t, m, PageDriver)
	expectView(t, m, "Australian Grand Prix")
}

func TestSlowResponseIsIgnored(t *testing.T) {
	newAPI(t)
	m, slow := start(PageResults)
	settle(m, press(m, 'd'))
	settle(m, slow)
	expectPage(t, m, PageWDC)
	expectView(t, m, "Russell")
}

func TestHTTPErrorIsShown(t *testing.T) {
	api := newAPI(t)
	delete(api.bodies, "/driverstandings/")
	m, cmd := start(PageWDC)
	settle(m, cmd)
	expectView(t, m, "404 Not Found")
}

func TestViewFitsWindow(t *testing.T) {
	api := newAPI(t)
	api.schedule = schedule(24)
	m, cmd := start(PageSeason)
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 16})
	settle(m, cmd)

	expectHeight := func(want int) {
		t.Helper()
		if got := lipgloss.Height(view(m)); got != want {
			t.Fatalf("view is %d lines tall, want %d\n%s", got, want, view(m))
		}
	}
	expectHeight(16)

	// The selected row stays visible all the way down and back up.
	for i := 2; i <= 24; i++ {
		press(m, 'j')
		expectView(t, m, fmt.Sprintf("Race number %d.", i))
	}
	for i := 23; i >= 1; i-- {
		press(m, 'k')
		expectView(t, m, fmt.Sprintf("Race number %d.", i))
	}

	press(m, 'G')
	press(m, '?')
	expectHeight(16)
	expectView(t, m, "Race number 24.")

	m.Update(tea.WindowSizeMsg{Width: 200, Height: 60})
	for i := 1; i <= 24; i++ {
		expectView(t, m, fmt.Sprintf("Race number %d.", i))
	}
}

func TestReadOnlyPageScrolls(t *testing.T) {
	api := newAPI(t)
	rows := make([]string, 22)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"number":"%d","Driver":{"familyName":"Driver-%d."}}`, i+1, i+1)
	}
	api.bodies["/1/qualifying/"] = raceTable(`{"raceName":"Australian Grand Prix","QualifyingResults":[` + strings.Join(rows, ",") + `]}`)
	m, cmd := start(PageSeason)
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 16})
	settle(m, cmd)
	settle(m, press(m, 'q'))
	expectPage(t, m, PageQuali)
	if got := lipgloss.Height(view(m)); got != 16 {
		t.Fatalf("view is %d lines tall\n%s", got, view(m))
	}

	expectView(t, m, "Driver-1.")
	press(m, 'j')
	if strings.Contains(view(m), "Driver-1.") {
		t.Fatalf("did not scroll\n%s", view(m))
	}
	press(m, 'G')
	expectView(t, m, "Driver-22.")
	press(m, 'k')
	if strings.Contains(view(m), "Driver-22.") {
		t.Fatalf("did not scroll back\n%s", view(m))
	}
}
