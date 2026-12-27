package app

import (
	"io"
	"testing"
	"time"
)

// 콘솔이 막혀 있어도(읽지 않는 파이프) 로그를 쓰는 쪽은 기다리지 않아야 한다
func TestConsoleWriterNeverBlocks(t *testing.T) {
	_, stuck := io.Pipe()
	c := newConsoleWriter(stuck)
	done := make(chan struct{})
	go func() {
		for i := 0; i < 2000; i++ {
			if n, err := c.Write([]byte("line\n")); n != 5 || err != nil {
				t.Errorf("Write = %d, %v", n, err)
			}
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("log write blocked by stuck console")
	}
}
