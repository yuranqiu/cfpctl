package calendar

import (
	"github.com/yuranqiu/cfpctl/internal/model"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestHistoricalSubmissionAndFutureNotification(t *testing.T) {
	now := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	conf := model.Conference{Slug: "example", Name: strings.Repeat("会", 30), Cycles: []model.Cycle{
		{Name: "2026", Deadline: "2026-01-01T12:00:00Z", Notification: "2026-03-04"},
		{Name: "2026", Abstract: "2026-01-01T12:00:00Z", Deadline: "2026-04-01T12:00:00Z"},
		{Name: "2026", Deadline: "2026-05-01T12:00:00Z"},
	}}
	events := ConferenceToEvents(&conf, now, []time.Duration{2 * time.Hour})
	if len(events) != 3 || events[1].UID == events[2].UID {
		t.Fatal(events)
	}
	out := GenerateICS(events, conf.Name)
	if !strings.Contains(out, "DTSTART;VALUE=DATE:20260304") || !strings.Contains(out, "TRIGGER:-PT2H") {
		t.Fatal(out)
	}
	for _, line := range strings.Split(out, "\r\n") {
		if len(line) > 75 || !utf8.ValidString(line) {
			t.Fatal(line)
		}
	}
}
