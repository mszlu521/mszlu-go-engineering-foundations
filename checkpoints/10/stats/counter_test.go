package stats

import "testing"

func TestCounter(t *testing.T) {
	for attempt := 0; attempt < 5; attempt++ {
		got, err := Count(4, 1000)
		if err != nil || got != 4000 {
			t.Fatal(got, err)
		}
	}
	if _, err := Count(0, 1); err == nil {
		t.Fatal("zero workers accepted")
	}
}
