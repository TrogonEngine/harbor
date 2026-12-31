package game

import (
	"syscall"
	"time"
)

type walkThread struct {
	tid, fd int
}

func (t *walkThread) close() {
	if t.tid != 0 && t.fd >= 0 {
		_ = syscall.Close(t.fd)
	}
	t.tid = 0
}

// Both callbacks are normally bound to their own OS thread. Reopen on a
// thread change so we cannot attribute the previous thread's counters.
func (t *walkThread) sample() walkClock {
	id := syscall.Gettid()
	if t.tid != id {
		t.close()
		t.tid = id
		fd, err := syscall.Open("/proc/thread-self/schedstat", syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		if err != nil {
			fd = -1
		}
		t.fd = fd
	}
	c := walkClock{thread: id, at: time.Now()}
	if t.fd >= 0 {
		var buf [96]byte
		if n, err := syscall.Pread(t.fd, buf[:], 0); err == nil && n > 0 {
			c.cpu, c.queue, c.valid = schedulerCounters(buf[:n])
		}
	}
	return c
}

func schedulerCounters(data []byte) (int64, int64, bool) {
	var fields [2]int64
	for i := range fields {
		start := len(data)
		for len(data) > 0 && data[0] >= '0' && data[0] <= '9' {
			digit := int64(data[0] - '0')
			if fields[i] > (1<<63-1-digit)/10 {
				return 0, 0, false
			}
			fields[i] = fields[i]*10 + digit
			data = data[1:]
		}
		if len(data) == start || len(data) == 0 || data[0] != ' ' {
			return 0, 0, false
		}
		data = data[1:]
	}
	return fields[0], fields[1], true
}
