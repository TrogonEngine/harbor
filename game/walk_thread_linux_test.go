package game

import "testing"

func TestSchedulerCounters(t *testing.T) {
	cpu, queue, ok := schedulerCounters([]byte("12345678900 45678912345 876543\n"))
	if !ok || cpu != 12345678900 || queue != 45678912345 {
		t.Fatal(cpu, queue, ok)
	}
	for _, s := range []string{"", "1", "1 ", "4 12", "-1 0 0", "1 9223372036854775808 0", "? 23 0"} {
		if _, _, ok := schedulerCounters([]byte(s)); ok {
			t.Errorf("accepted %q", s)
		}
	}
}
