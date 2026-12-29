//go:build linux

package internal

import (
	"syscall"
	"testing"
	"unsafe"
)

func BenchmarkRawSyscall(b *testing.B) {
	fd, err := syscall.EpollCreate1(0)
	if err != nil {
		b.Fatal(err)
	}
	events := make([]Event, 128)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, errno := syscall.RawSyscall6(
			syscall.SYS_EPOLL_WAIT,
			uintptr(fd),
			uintptr(unsafe.Pointer(&events[0])),
			uintptr(len(events)),
			uintptr(0), // timeout
			0, 0,
		)
		if errno != 0 {
			var err error = errno
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
}

func BenchmarkSyscall(b *testing.B) {
	fd, err := syscall.EpollCreate1(0)
	if err != nil {
		b.Fatal(err)
	}
	events := make([]Event, 128)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, errno := syscall.Syscall6(
			syscall.SYS_EPOLL_WAIT,
			uintptr(fd),
			uintptr(unsafe.Pointer(&events[0])),
			uintptr(len(events)),
			uintptr(0), // timeout
			0, 0,
		)
		if errno != 0 {
			var err error = errno
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
}

// Run with -race or -gcflags=all=-d=checkptr=1 to check pointer alignment.
// Consecutive packed epoll events have differently aligned data fields on amd64.
func TestPollBatchSlots(t *testing.T) {
	p, err := NewPoller()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	var calls [2]int
	for i := range calls {
		fd, err := NewEventFd(true)
		if err != nil {
			t.Fatal(err)
		}
		defer fd.Close()
		fd.Slot().Set(ReadEvent, func(err error) {
			if err != nil {
				t.Error(err)
			}
			calls[i]++
		})
		if err := p.SetRead(fd.Slot()); err != nil {
			t.Fatal(err)
		}
		if _, err := fd.Write(1); err != nil {
			t.Fatal(err)
		}
	}
	n, err := p.Poll(0)
	if err != nil || n != 2 || calls != [2]int{1, 1} {
		t.Fatalf("Poll(0) = (%d, %v), calls = %v; want two events and one call per slot", n, err, calls)
	}
}
