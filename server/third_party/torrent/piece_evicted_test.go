package torrent

import (
	"io"
	"testing"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

type evictedStorage struct{ complete bool }

func (s evictedStorage) Piece(metainfo.Piece) storage.PieceImpl { return s }
func (evictedStorage) Close() error                             { return nil }
func (evictedStorage) ReadAt([]byte, int64) (int, error)        { return 0, io.EOF }
func (evictedStorage) WriteAt(b []byte, _ int64) (int, error)   { return len(b), nil }
func (evictedStorage) MarkComplete() error                      { return nil }
func (evictedStorage) MarkNotComplete() error                   { return nil }
func (s evictedStorage) Completion() storage.Completion {
	return storage.Completion{Complete: s.complete, Ok: true}
}

func evictedFixture(t *testing.T, stillComplete bool) (*connection, *Piece) {
	cn := chokeFixture(2)
	t.Cleanup(func() { stopChokeFixture(cn) })
	cn.t.storage = &storage.Torrent{TorrentImpl: evictedStorage{stillComplete}}
	piece := &cn.t.pieces[0]
	piece.storageCompletionOk = true
	piece.unpendChunkIndex(0)
	cn.onDirtiedPiece(0)
	return cn, piece
}

func TestEvictedPieceForgetsReceivedChunks(t *testing.T) {
	cn, piece := evictedFixture(t, false)
	firstChunk := newRequest(0, 0, cn.t.chunkSize)
	if !cn.t.haveChunk(firstChunk) {
		t.Fatal("fixture has no received chunk")
	}
	piece.DataEvicted()
	if cn.t.haveChunk(firstChunk) {
		t.Fatal("chunk is reported as available after storage dropped it")
	}
	if len(piece.dirtiers) != 0 || len(cn.peerTouchedPieces) != 0 {
		t.Fatal("peers are still held responsible for the dropped data")
	}
}

func TestPieceStillInStorageKeepsItsPeers(t *testing.T) {
	_, piece := evictedFixture(t, true)
	piece.t.completedPieces.Add(0)
	piece.DataEvicted()
	if len(piece.dirtiers) == 0 {
		t.Fatal("bookkeeping of a complete piece was dropped")
	}
}
