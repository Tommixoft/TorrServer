package torrstor

import (
	"io"
	"testing"
	"time"

	"github.com/anacrolix/torrent"
)

// positionReader records what a Reader asks of the library reader below it.
type positionReader struct {
	torrent.Reader
	position  int64
	readahead int64
	closed    bool
}

func (r *positionReader) Close() error {
	r.closed = true
	return nil
}

func (r *positionReader) Seek(offset int64, whence int) (int64, error) {
	if whence == io.SeekCurrent {
		offset += r.position
	}
	r.position = offset
	return offset, nil
}

func (r *positionReader) SetReadahead(length int64) {
	r.readahead = length
}

func readerAt(position, readahead int64) (*Reader, *positionReader) {
	cache := NewCache(64<<20, nil)
	below := &positionReader{position: position, readahead: readahead}
	reader := &Reader{Reader: below, cache: cache, offset: position, readahead: readahead, isUse: true}
	cache.readers[reader] = struct{}{}
	cache.readers[&Reader{}] = struct{}{}
	return reader, below
}

func longAgo() int64 {
	return time.Now().Unix() - readerIdleSeconds - 1
}

func TestReaderWaitingForDataKeepsItsPosition(t *testing.T) {
	reader, below := readerAt(5<<30, 16<<20)
	reader.beginRead()
	reader.lastAccess = longAgo()
	reader.checkReader()
	if !reader.isUse || below.position != 5<<30 {
		t.Fatalf("a reader waiting for data was moved to %d", below.position)
	}

	reader.endRead()
	reader.lastAccess = longAgo()
	reader.checkReader()
	if reader.isUse {
		t.Fatal("a reader that stopped reading is still active")
	}
}

func TestReadOfDisconnectedPlayerIsEnded(t *testing.T) {
	for _, isOnlyReader := range []bool{false, true} {
		reader, below := readerAt(5<<30, 16<<20)
		if isOnlyReader {
			reader.cache.readers = map[*Reader]struct{}{reader: {}}
		}
		reader.beginRead()
		reader.lastAccess = longAgo()
		reader.checkReader()
		if below.closed {
			t.Fatal("the read of a connected player was ended")
		}
		reader.ClientGone()
		reader.checkReader()
		if !below.closed {
			t.Fatalf("only reader %v: the read still waits without a player", isOnlyReader)
		}
	}
}

func TestDisconnectedPlayerWithRecentReadIsLeftAlone(t *testing.T) {
	reader, below := readerAt(5<<30, 16<<20)
	reader.beginRead()
	reader.lastAccess = time.Now().Unix()
	reader.ClientGone()
	reader.checkReader()
	if below.closed || !reader.isUse {
		t.Fatal("a reader that just got data was ended")
	}
}

func TestPausedReaderResumesWhereItWas(t *testing.T) {
	reader, below := readerAt(5<<30, 16<<20)
	reader.lastAccess = longAgo()
	reader.checkReader()
	if reader.isUse || below.position != 0 || below.readahead != 0 {
		t.Fatal("a paused reader still asks for data")
	}
	reader.beginRead()
	if !reader.isUse || below.position != 5<<30 || below.readahead != 16<<20 {
		t.Fatalf("resumed at %d with readahead %d", below.position, below.readahead)
	}
}

func TestOnlyReaderIsNeverDeactivated(t *testing.T) {
	reader, _ := readerAt(5<<30, 16<<20)
	reader.cache.readers = map[*Reader]struct{}{reader: {}}
	reader.lastAccess = longAgo()
	reader.checkReader()
	if !reader.isUse {
		t.Fatal("the only reader was deactivated")
	}
}
