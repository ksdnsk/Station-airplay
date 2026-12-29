package main

import (
	"context"
	"testing"
	"time"
)

func TestSenderResumeClearsLocalPauseWindow(t *testing.T) {
	c, r, s := testControls()
	ind := &mockIndicationStation{mockStation: s}
	c.station = ind
	c.cfg.NativeVolume = false
	off := false
	c.cfg.SpectrumMode, c.cfg.Spectrum = "palette", &off
	c.spectrum = newSpectrumTap(t.TempDir())
	c.spectrum.coverColor, c.spectrum.haveCoverColor = [3]float64{1, 0, 0}, true
	r.s.Connected = true
	ctx := context.Background()
	now := time.Now()

	// Sender paused by voice: the local window is armed while the sender
	// already reports non-playing state.
	r.s.Active = false
	r.s.PlayerState = "Stopped"
	if err := c.tick(ctx, now); err != nil {
		t.Fatal(err)
	}
	c.pausedUntil = now.Add(30 * time.Minute)
	if err := c.tick(ctx, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if c.ledPlay.Load() || c.ledSolid.Load() {
		t.Fatal("paused sender must keep the calm frame")
	}

	// A tick that still sees Playing from before the pause command must not
	// accidentally drop the window while lastState is also Playing.
	c.lastState.PlayerState = "Playing"
	r.s.Active = true
	r.s.PlayerState = "Playing"
	if err := c.tick(ctx, now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if c.pausedUntil.IsZero() {
		t.Fatal("same-state Playing tick cleared the local pause window")
	}

	// Sender resumes from Playing after the paused state: now clear it and
	// hand the ring back to the artwork fill.
	r.s.PlayerState = "Paused"
	if err := c.tick(ctx, now.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	r.s.PlayerState = "Playing"
	if err := c.tick(ctx, now.Add(4*time.Second)); err != nil {
		t.Fatal(err)
	}
	if !c.pausedUntil.IsZero() {
		t.Fatal("sender resume left the local pause window armed")
	}
	if c.ledPlay.Load() || !c.ledSolid.Load() {
		t.Fatalf("artwork fill not restored: play=%t solid=%t", c.ledPlay.Load(), c.ledSolid.Load())
	}
}
