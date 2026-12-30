package reading

import (
	"testing"
	"time"
)

func TestStampsOfAChangeOfStatus(t *testing.T) {
	tests := []struct {
		name     string
		from, to *Status
		underway bool
		want     Stamps
	}{
		{"opened for the first time", nil, new(StatusReading), false, Stamps{Start: true}},
		{"taken up after wanting to", new(StatusWantToRead), new(StatusReading), false, Stamps{Start: true}},
		{"read on", new(StatusReading), new(StatusReading), true, Stamps{}},
		{"finished", new(StatusReading), new(StatusRead), true, Stamps{Finish: true}},
		{"finished before lum knew of it", nil, new(StatusRead), false, Stamps{Finish: true}},
		{"read again", new(StatusRead), new(StatusReading), false, Stamps{Start: true}},
		{"abandoned", new(StatusReading), new(StatusAbandoned), true, Stamps{}},
		{"taken up after being abandoned", new(StatusAbandoned), new(StatusReading), true, Stamps{}},
		{"left without a status", new(StatusReading), nil, true, Stamps{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StampsOf(tt.from, tt.to, tt.underway); got != tt.want {
				t.Errorf("StampsOf = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestADayIsACalendarDate(t *testing.T) {
	if got := DayOf(time.Date(1899, time.December, 1, 23, 59, 0, 0, time.UTC)); got != "1899-12-01" {
		t.Errorf("DayOf = %s, want 1899-12-01", got)
	}
	for day, valid := range map[string]bool{"2024-02-29": true, "2023-02-29": false, "1899": false, "": false} {
		if err := ValidateDay(day); (err == nil) != valid {
			t.Errorf("ValidateDay(%q) = %v, want valid = %v", day, err, valid)
		}
	}
}
