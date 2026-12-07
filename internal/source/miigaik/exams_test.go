package miigaik

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/LeezyWannaFall/Lunara/internal/schedule"
)

func TestParseExams(t *testing.T) {
	cal := testCalendar(t)
	file, err := os.Open("testdata/exams.html")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	got, err := ParseExams(file, 1306, cal)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != schedule.Published || len(got.Exams) != 2 || got.Exams[0].Subject != "Высшая математика" || got.Exams[0].Kind != "Экзамен" || got.Hash == "" {
		t.Fatalf("unexpected exams: %+v", got)
	}
}

func TestParseExamsUnpublished(t *testing.T) {
	file, err := os.Open("testdata/exams_empty.html")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	got, err := ParseExams(file, 1306, testCalendar(t))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != schedule.Unpublished || len(got.Exams) != 0 {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestParseExamsRejectsBrokenPage(t *testing.T) {
	_, err := ParseExams(strings.NewReader(`<html><body><div id="exam-schedule-results"></div></body></html>`), 1306, testCalendar(t))
	if !errors.Is(err, ErrUnexpectedPage) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseCurrentExams(t *testing.T) {
	page, err := os.ReadFile("testdata/exams_current.html")
	if err != nil {
		t.Fatal(err)
	}
	cal := testCalendar(t)
	got, err := ParseExams(strings.NewReader(string(page)), 1306, cal)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != schedule.Published || len(got.Exams) != 3 {
		t.Fatalf("unexpected schedule: %+v", got)
	}
	exam := got.Exams[0]
	if exam.Date.Format("2006-01-02") != "2027-01-12" || exam.StartMinute != 18*60 ||
		exam.Subject != "Обеспечение качества работ по созданию кадастра" ||
		len(exam.Teachers) != 1 || exam.Teachers[0] != "Проскурин Александр Геннадьевич" ||
		len(exam.Rooms) != 1 || exam.Rooms[0].Name != "42" || exam.Rooms[0].Building != "Старый корпус" {
		t.Fatalf("unexpected first exam: %+v", exam)
	}

	for _, damaged := range []string{
		strings.Replace(string(page), "<span>10:00</span>", "<span>25:00</span>", 1),
		strings.Replace(string(page), "<h4>Управление развитием регионов</h4>", "<h4></h4>", 1),
	} {
		if _, err := ParseExams(strings.NewReader(damaged), 1306, cal); !errors.Is(err, ErrUnexpectedPage) {
			t.Fatalf("expected rejection of partially invalid page, got %v", err)
		}
	}
}
