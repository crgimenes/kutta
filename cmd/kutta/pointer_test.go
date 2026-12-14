package main

import "testing"

// The release edge is the one piece of pointer logic this app owns rather than
// taking from minigui, and a wrong edge means a drag never ends.
func TestPointerReleaseEdge(t *testing.T) {
	var p pointer

	p.set(10, 20, true, true)
	if p.released {
		t.Error("the frame a press starts should not also report a release")
	}
	if !p.pressed || !p.down {
		t.Error("a press should report both down and pressed")
	}

	p.set(12, 20, true, false)
	if p.released {
		t.Error("holding should not report a release")
	}
	if p.pressed {
		t.Error("holding should not keep reporting a press")
	}

	p.set(12, 20, false, false)
	if !p.released {
		t.Error("lifting should report exactly one release")
	}

	p.set(12, 20, false, false)
	if p.released {
		t.Error("the release should last a single frame")
	}
}

// A drag has to keep reporting the moving position while it is held, since the
// editor re-reads it every frame to move the vertex under the pointer.
func TestPointerTracksPositionWhileHeld(t *testing.T) {
	var p pointer

	p.set(10, 20, true, true)
	p.set(48, 64, true, false)

	x, y := p.pos()
	if x != 48 || y != 64 {
		t.Errorf("pos() = (%d, %d), want the moved position (48, 64)", x, y)
	}
	fx, fy := p.posF()
	if fx != 48 || fy != 64 {
		t.Errorf("posF() = (%v, %v), want (48, 64)", fx, fy)
	}
}

// A press with no prior frame must not look like a release, which would fire
// selectAt on the very first tap after the editor opens.
func TestPointerFirstFrameIsNotARelease(t *testing.T) {
	var p pointer

	p.set(5, 5, false, false)
	if p.released {
		t.Error("an idle first frame should not report a release")
	}
}

// The second finger of a pinch lifts minigui's pointer, which reads here as a
// release; it must not also count as a bare click that selects or clears.
func TestPinchReleaseIsNoClick(t *testing.T) {
	var p pointer

	p.set(10, 10, true, true)
	p.setPinch(0, 0, 0)
	p.set(10, 10, false, false)
	p.setPinch(1, 60, 10)
	if !p.released || !p.pinched {
		t.Fatalf("second finger landing: released=%v pinched=%v, want both", p.released, p.pinched)
	}

	p.set(10, 10, false, false)
	p.setPinch(0, 0, 0)
	if !p.pinched {
		t.Error("pinched should hold after the fingers lift, until the next press")
	}

	p.set(30, 30, true, true)
	p.setPinch(0, 0, 0)
	if p.pinched {
		t.Error("a fresh press should start clean")
	}
}

func TestZoomInputPinchAnchorsBetweenFingers(t *testing.T) {
	g := &Game{}
	g.ptr.setPinch(1.25, 100, 80)

	factor, x, y, ok := g.zoomInput(5, 5, true)
	if !ok || factor != 1.25 || x != 100 || y != 80 {
		t.Errorf("zoomInput = (%v, %v, %v, %v), want (1.25, 100, 80, true)", factor, x, y, ok)
	}

	g.ptr.setPinch(1.25, -10, 80)
	_, _, _, ok = g.zoomInput(5, 5, true)
	if ok {
		t.Error("a pinch centred outside the canvas should not zoom it")
	}
}
