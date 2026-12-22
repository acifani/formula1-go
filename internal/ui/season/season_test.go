package season

import (
	"encoding/json"
	"testing"

	"github.com/acifani/formula1-go/pkg/api"
)

func TestScheduleSessionTimes(t *testing.T) {
	var schedule api.ScheduleTable
	err := json.Unmarshal([]byte(`{"Races":[{
		"FirstPractice":{"date":"2026-03-06","time":"01:30:00Z"},
		"ThirdPractice":{"date":"2026-03-07","time":"02:45:00Z"},
		"Qualifying":{"date":"2026-03-07"}
	}]}`), &schedule)
	if err != nil {
		t.Fatal(err)
	}

	row := generateRows(&schedule)[0]
	for column, want := range map[int]string{
		3: " 6 Mar 26 01:30",
		4: "", // no second practice
		5: " 7 Mar 26 02:45",
		6: " 7 Mar 26", // time not known
	} {
		if row[column] != want {
			t.Errorf("column %d is %q, want %q", column, row[column], want)
		}
	}
}
