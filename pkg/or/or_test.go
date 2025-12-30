package or

import (
	"testing"
	"time"
)

func TestOr_EmptyChannels(t *testing.T) {
	done := Or()
	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("channel must be closed immediately")
	}
}

func TestOr_SingleChannel(t *testing.T) {
	ch := make(chan interface{})
	result := Or(ch)
	if result != ch {
		t.Error("the same channel must be returned")
	}
	close(ch)
	select {
	case _, ok := <-result:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("channel must be closed")
	}
}

func TestOr_TwoChannels_FirstCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	done := Or(ch1, ch2)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch1)
	}()

	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("channel must close after the first channel is closed")
	}
}

func TestOr_TwoChannels_SecondCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	done := Or(ch1, ch2)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch2)
	}()

	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("channel must close after the second channel is closed")
	}
}

func TestOr_MultipleChannels_FirstCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})
	ch4 := make(chan interface{})
	done := Or(ch1, ch2, ch3, ch4)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch1)
	}()

	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("channel must close after the first channel is closed")
	}
}

func TestOr_MultipleChannels_LastCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})
	ch4 := make(chan interface{})
	done := Or(ch1, ch2, ch3, ch4)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch4)
	}()

	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("channel must close after the last channel is closed")
	}
}

func TestOr_MultipleChannels_MiddleCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})
	done := Or(ch1, ch2, ch3)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch2)
	}()

	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("channel must close after the middle channel is closed")
	}
}

func TestOr_AlreadyClosedChannels(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	close(ch1)
	close(ch2)

	done := Or(ch1, ch2)
	select {
	case _, ok := <-done:
		if ok {
			t.Error("channel must be closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("channel must be closed immediately")
	}
}
