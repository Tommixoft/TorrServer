package torrent

import (
	"crypto/sha1"
	"io"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	pp "github.com/anacrolix/torrent/peer_protocol"
	"github.com/anacrolix/torrent/storage"
)

const leftoverPieceLength = 128 << 10

// leftoverStorage has data from an earlier run in every piece and doesn't know if it's correct.
type leftoverStorage struct {
	mu       sync.Mutex
	damaged  map[int]bool
	verified map[int]bool
	// The pieces in the order in which reading them started.
	started []int
	// Called on every read, if set.
	onRead func()
}

type leftoverPiece struct {
	*leftoverStorage
	index int
}

func (s *leftoverStorage) OpenTorrent(*metainfo.Info, metainfo.Hash) (storage.TorrentImpl, error) {
	return s, nil
}

func (s *leftoverStorage) Close() error { return nil }

func (s *leftoverStorage) Piece(p metainfo.Piece) storage.PieceImpl {
	return leftoverPiece{s, p.Index()}
}

func (s *leftoverStorage) startedPieces() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.started)
}

func (s *leftoverStorage) checkedPieces() map[int]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	checked := make(map[int]bool)
	for piece, correct := range s.verified {
		checked[piece] = correct
	}
	return checked
}

func (p leftoverPiece) ReadAt(b []byte, off int64) (int, error) {
	p.mu.Lock()
	if off == 0 {
		p.started = append(p.started, p.index)
	}
	onRead := p.onRead
	p.mu.Unlock()
	if onRead != nil {
		onRead()
	}
	n := int(min(int64(len(b)), leftoverPieceLength-off))
	for i := range b[:n] {
		b[i] = byte(p.index)
		if p.damaged[p.index] {
			b[i] = 0xff
		}
	}
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}

func (p leftoverPiece) WriteAt(b []byte, _ int64) (int, error) { return len(b), nil }

func (p leftoverPiece) mark(correct bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.verified[p.index] = correct
	return nil
}

func (p leftoverPiece) MarkComplete() error    { return p.mark(true) }
func (p leftoverPiece) MarkNotComplete() error { return p.mark(false) }

func (p leftoverPiece) Completion() storage.Completion {
	p.mu.Lock()
	defer p.mu.Unlock()
	correct, known := p.verified[p.index]
	return storage.Completion{Complete: correct, Ok: known}
}

func openLeftovers(t *testing.T, pieces int, damaged ...int) (*Torrent, *leftoverStorage) {
	leftovers := &leftoverStorage{damaged: make(map[int]bool), verified: make(map[int]bool)}
	for _, piece := range damaged {
		leftovers.damaged[piece] = true
	}
	var hashes []byte
	for i := range pieces {
		data := make([]byte, leftoverPieceLength)
		for j := range data {
			data[j] = byte(i)
		}
		hash := sha1.Sum(data)
		hashes = append(hashes, hash[:]...)
	}
	info := bencode.MustMarshal(metainfo.Info{Name: "video", PieceLength: leftoverPieceLength, Length: int64(pieces) * leftoverPieceLength, Pieces: hashes})
	cl, _ := fallbackClient(t, EncryptionPolicy{})
	tor, _, err := cl.AddTorrentSpec(&TorrentSpec{InfoHash: metainfo.HashBytes(info), InfoBytes: info, Storage: leftovers})
	if err != nil {
		t.Fatal(err)
	}
	return tor, leftovers
}

func eventually(t *testing.T, what string, condition func() bool) {
	for range 200 {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never happened: ", what)
}

func TestLeftoverPiecesAreCheckedOnlyWhenNeededSoon(t *testing.T) {
	tor, leftovers := openLeftovers(t, 50)
	for piece, priority := range map[int]piecePriority{
		10: PiecePriorityNow,
		11: PiecePriorityNext,
		12: PiecePriorityReadahead,
		13: PiecePriorityHigh,
		14: PiecePriorityNormal,
	} {
		tor.Piece(piece).SetPriority(priority)
	}
	eventually(t, "check of the pieces that are needed soon", func() bool {
		checked := leftovers.checkedPieces()
		return checked[10] && checked[11] && checked[12] && checked[13]
	})
	if checked := leftovers.checkedPieces(); len(checked) != 4 {
		t.Fatalf("checked %v", checked)
	}

	tor.Piece(14).SetPriority(PiecePriorityReadahead)
	eventually(t, "check of a piece that became urgent", func() bool { return leftovers.checkedPieces()[14] })
}

func TestCorrectLeftoverPieceIsReadWithoutPeers(t *testing.T) {
	tor, _ := openLeftovers(t, 20)
	reader := tor.NewReader()
	defer reader.Close()
	reader.Seek(10*leftoverPieceLength, io.SeekStart)
	data := make([]byte, 2*leftoverPieceLength)
	if _, err := io.ReadFull(reader, data); err != nil {
		t.Fatal(err)
	}
	if data[0] != 10 || data[len(data)-1] != 11 {
		t.Fatalf("read data of pieces %d and %d", data[0], data[len(data)-1])
	}
}

func TestDamagedLeftoverPieceIsDownloadedAgain(t *testing.T) {
	tor, leftovers := openLeftovers(t, 20, 5)
	reader := tor.NewReader()
	defer reader.Close()
	reader.SetResponsive()
	reader.SetReadahead(leftoverPieceLength)
	reader.Seek(5*leftoverPieceLength, io.SeekStart)
	readEnded := make(chan struct{})
	go func() {
		reader.Read(make([]byte, 100))
		close(readEnded)
	}()
	eventually(t, "damaged piece fails its check", func() bool {
		correct, checked := leftovers.checkedPieces()[5]
		return checked && !correct
	})
	eventually(t, "damaged piece is requested from peers", func() bool {
		tor.cl.lock()
		defer tor.cl.unlock()
		return tor.pendingPieces.Contains(5)
	})
	select {
	case <-readEnded:
		t.Fatal("damaged data was given to the reader")
	default:
	}
}

func TestInitialChecksTakeTurns(t *testing.T) {
	tor, leftovers := openLeftovers(t, 50)
	proceed := make(chan struct{})
	leftovers.onRead = func() { <-proceed }
	isStarted := func(pieces ...int) func() bool {
		return func() bool { return slices.Equal(leftovers.startedPieces(), pieces) }
	}

	for piece := 5; piece < 10; piece++ {
		tor.Piece(piece).SetPriority(PiecePriorityReadahead)
	}
	eventually(t, "check of the first piece", isStarted(5))
	tor.Piece(40).SetPriority(PiecePriorityNow)
	eventually(t, "check of the piece that a reader waits for", isStarted(5, 40))
	tor.Piece(41).SetPriority(PiecePriorityNow)
	tor.Piece(7).SetPriority(PiecePriorityNone)
	time.Sleep(50 * time.Millisecond)
	if !isStarted(5, 40)() {
		t.Fatalf("more than two checks run at once: %v", leftovers.startedPieces())
	}
	close(proceed)
	eventually(t, "the other checks, the most urgent first", isStarted(5, 40, 41, 6, 8, 9))
}

func TestClosingEndsRunningChecks(t *testing.T) {
	tor, leftovers := openLeftovers(t, 50)
	proceed := make(chan struct{})
	var reads atomic.Int32
	leftovers.onRead = func() {
		reads.Add(1)
		<-proceed
	}
	for piece := range 10 {
		tor.Piece(piece).SetPriority(PiecePriorityReadahead)
	}
	eventually(t, "check of a piece", func() bool { return reads.Load() == 1 })

	dropped := make(chan struct{})
	go func() {
		tor.Drop()
		close(dropped)
	}()
	eventually(t, "closing", tor.closing.Load)
	close(proceed)
	<-dropped
	if reads.Load() != 1 {
		t.Fatalf("closing waited for %d reads", reads.Load())
	}
	time.Sleep(50 * time.Millisecond)
	if checked := leftovers.checkedPieces(); len(checked) != 0 || reads.Load() != 1 {
		t.Fatalf("after closing, %d reads gave %v", reads.Load(), checked)
	}
}

func TestPiecesThatAwaitTheirCheckAreNotRequested(t *testing.T) {
	const pieces = 6
	cn := chokeFixture(pieces)
	defer stopChokeFixture(cn)
	cn.PeerChoked = false
	cn.PeerMaxRequests = 10000
	cn.pipeline.rate = 10000
	cn.t.readers = map[*reader]struct{}{{pieces: pieceRange{0, pieces}}: {}}
	cn.t.pendingPieces.Clear()

	const verified, waiting, running, failedCheck = 0, 1, 2, 3
	cn.t.completedPieces.Add(verified)
	cn.t.pieces[waiting].storageCompletionOk = false
	cn.t.pieces[running].storageCompletionOk = false
	cn.t.pieces[running].initialCheck = initialCheckRunning
	cn.t.pieces[failedCheck].initialCheck = initialCheckDone

	cn.fillWriteBuffer(func(pp.Message) bool { return true })
	requested := make(map[int]bool)
	for r := range cn.requests {
		requested[r.Index.Int()] = true
	}
	for piece, expected := range []bool{false, false, false, true, true, true} {
		if requested[piece] != expected {
			t.Errorf("piece %d requested: %v", piece, requested[piece])
		}
		if wanted := cn.t.wantPieceIndex(piece); wanted != expected {
			t.Errorf("piece %d wanted: %v", piece, wanted)
		}
	}
}
