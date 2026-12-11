package qr

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestRealQREncode(t *testing.T) {
	if os.Getenv("DEVTOTE_INTEGRATION") == "" {
		t.Skip("set DEVTOTE_INTEGRATION=1 to run installed qrencode")
	}
	if _, err := exec.LookPath(Command); err != nil {
		t.Skip("qrencode is not installed")
	}
	var state State // RunContext must apply the same defaults as View.
	updates := make(chan func(), 1)
	state.RunContext(context.Background(), "https://github.com/Marlowick/DevTote", func(update func()) {
		updates <- update
	})
	select {
	case update := <-updates:
		update()
	case <-time.After(10 * time.Second):
		t.Fatal("qrencode did not return")
	}
	if state.image.Err() != nil {
		t.Fatal(state.image.Err())
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(state.image.Data()))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		t.Fatalf("invalid QR PNG: config=%+v err=%v", config, err)
	}
}
