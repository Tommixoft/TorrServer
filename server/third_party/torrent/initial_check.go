package torrent

import (
	"errors"
	"io"
	"sync/atomic"
)

// Storage can have data from an earlier run without knowing if it's complete and correct. Such a
// piece is checked before it is used, when it's needed soon. The checks take turns, because each one
// reads and hashes a whole piece, and a reader waits for the most urgent of them.

// awaitsInitialCheck reports whether storage may have the piece already, so that it must not be
// requested from peers yet.
func (p *Piece) awaitsInitialCheck() bool {
	return !p.storageCompletionOk && p.initialCheck != initialCheckDone
}

// updateInitialCheck schedules the check of a piece whose completion storage doesn't know, or drops
// it when the piece isn't needed soon anymore.
func (t *Torrent) updateInitialCheck(piece pieceIndex, priority piecePriority) {
	if priority < PiecePriorityHigh {
		delete(t.scheduledChecks, piece)
		return
	}
	if t.scheduledChecks == nil {
		t.scheduledChecks = make(map[pieceIndex]piecePriority)
	}
	t.scheduledChecks[piece] = priority
	if t.runningChecks < allowedChecks(priority) {
		t.startInitialChecks()
	}
}

// allowedChecks returns how many checks can run at once to start one with the given priority. A piece
// that a reader waits for doesn't wait for the check of another one.
func allowedChecks(priority piecePriority) int {
	if priority == PiecePriorityNow {
		return 2
	}
	return 1
}

func (t *Torrent) startInitialChecks() {
	for !t.closed.IsSet() && len(t.scheduledChecks) != 0 {
		piece := t.mostUrgentCheck()
		if t.runningChecks >= allowedChecks(t.scheduledChecks[piece]) {
			return
		}
		delete(t.scheduledChecks, piece)
		p := &t.pieces[piece]
		if p.storageCompletionOk {
			continue
		}
		p.initialCheck = initialCheckRunning
		t.runningChecks++
		t.queuePieceCheck(piece)
	}
}

// mostUrgentCheck returns the scheduled piece with the highest priority, and the first of those.
func (t *Torrent) mostUrgentCheck() (urgent pieceIndex) {
	highest := PiecePriorityNone
	for piece, priority := range t.scheduledChecks {
		if priority > highest || priority == highest && piece < urgent {
			urgent, highest = piece, priority
		}
	}
	return
}

func (t *Torrent) initialCheckEnded(p *Piece) {
	if p.initialCheck != initialCheckRunning {
		return
	}
	p.initialCheck = initialCheckDone
	t.runningChecks--
	t.startInitialChecks()
}

type initialCheckState byte

const (
	initialCheckNotStarted initialCheckState = iota
	initialCheckRunning
	initialCheckDone
)

var errTorrentClosing = errors.New("torrent is closing")

// closingReader ends the reading of a piece's data when the torrent closes. Closing holds the Client
// lock and waits for the running hash checks, which can take seconds on slow storage.
type closingReader struct {
	io.Reader
	closing *atomic.Bool
}

func (r closingReader) Read(b []byte) (int, error) {
	if r.closing.Load() {
		return 0, errTorrentClosing
	}
	return r.Reader.Read(b)
}
