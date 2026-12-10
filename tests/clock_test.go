package unixid__test

import (
	"testing"

	"webtyp.com/time"
	"webtyp.com/unixid"
)

// An id is minted on the server's time: the machine's clock plus the measured difference.
func TestCorrectMintsOnTheServersTime(t *testing.T) {
	gen, err := unixid.NewForReplica(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	hour := int64(3600e9)
	gen.Correct(hour)
	ts, _, err := gen.Parse(gen.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if want := int64(time.NowNano()) + hour; ts < want-5e9 || ts > want+5e9 {
		t.Fatalf("id at %d, want about %d (an hour ahead of the machine)", ts, want)
	}
}

// After seeing an instant, no id is minted before it, whatever the machine's clock says.
func TestObserveNeverMintsBeforeWhatWasSeen(t *testing.T) {
	gen, err := unixid.NewForReplica(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	seen := int64(time.NowNano()) + int64(3600e9)
	gen.Observe(seen)
	ts, _, err := gen.Parse(gen.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if ts <= seen {
		t.Fatalf("id at %d, want after the instant seen %d", ts, seen)
	}
}
