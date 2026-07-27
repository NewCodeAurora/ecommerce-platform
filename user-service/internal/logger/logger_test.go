package logger

import "testing"

func TestNewLogger(t *testing.T) {

	log := New("INFO")

	if log == nil {
		t.Fatal("logger should not be nil")
	}
}
