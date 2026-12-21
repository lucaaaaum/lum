package reading

import "testing"

func TestProgressedMovesTheStatusOnAsTheBookIsRead(t *testing.T) {
	tests := []struct {
		name            string
		current         *Status
		total           float64
		resumeAbandoned bool
		want            *Status
	}{
		{"opened for the first time", nil, 0.01, true, new(StatusReading)},
		{"opened after wanting to read it", new(StatusWantToRead), 0.2, true, new(StatusReading)},
		{"read on", new(StatusReading), 0.5, true, new(StatusReading)},
		{"finished", new(StatusReading), 1, true, new(StatusRead)},
		{"finished at one sitting", nil, 1, true, new(StatusRead)},
		{"reread", new(StatusRead), 0.1, true, new(StatusRead)},
		{"abandoned and taken up again", new(StatusAbandoned), 0.3, true, new(StatusReading)},
		{"abandoned and only looked into", new(StatusAbandoned), 0.3, false, new(StatusAbandoned)},
		{"abandoned and finished after all", new(StatusAbandoned), 1, false, new(StatusRead)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Progressed(tt.current, tt.total, tt.resumeAbandoned)
			if got == nil || *got != *tt.want {
				t.Errorf("Progressed(%v, %v, %v) = %v, want %s", tt.current, tt.total, tt.resumeAbandoned, got, *tt.want)
			}
		})
	}
}
