package reading

import "testing"

func TestProgressedMovesTheStatusOnAsTheBookIsRead(t *testing.T) {
	tests := []struct {
		name    string
		current *Status
		total   float64
		want    *Status
	}{
		{"opened for the first time", nil, 0.01, new(StatusReading)},
		{"opened after wanting to read it", new(StatusWantToRead), 0.2, new(StatusReading)},
		{"read on", new(StatusReading), 0.5, new(StatusReading)},
		{"finished", new(StatusReading), 1, new(StatusRead)},
		{"finished at one sitting", nil, 1, new(StatusRead)},
		{"reread", new(StatusRead), 0.1, new(StatusRead)},
		{"abandoned and opened again", new(StatusAbandoned), 0.3, new(StatusAbandoned)},
		{"abandoned and finished after all", new(StatusAbandoned), 1, new(StatusRead)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Progressed(tt.current, tt.total)
			if got == nil || *got != *tt.want {
				t.Errorf("Progressed(%v, %v) = %v, want %s", tt.current, tt.total, got, *tt.want)
			}
		})
	}
}
