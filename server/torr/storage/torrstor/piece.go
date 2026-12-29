package torrstor

import (
	"sync/atomic"

	"github.com/anacrolix/torrent/storage"
)

type Piece struct {
	storage.PieceImpl `json:"-"`

	Id   int   `json:"-"`
	Size int64 `json:"size"`

	Complete bool  `json:"complete"`
	Accessed int64 `json:"accessed"`
	// unverified is set while it isn't known whether the stored data is complete and correct.
	unverified atomic.Bool

	mPiece *MemPiece  `json:"-"`
	dPiece *DiskPiece `json:"-"`

	cache *Cache `json:"-"`
}

func NewPiece(id int, length int64, cache *Cache) *Piece {
	p := &Piece{
		Id:    id,
		cache: cache,
	}

	if cache.useDisk {
		p.dPiece = NewDiskPiece(p, length)
	} else {
		p.mPiece = NewMemPiece(p)
	}
	return p
}

func (p *Piece) WriteAt(b []byte, off int64) (n int, err error) {
	if p.dPiece != nil {
		return p.dPiece.WriteAt(b, off)
	} else {
		return p.mPiece.WriteAt(b, off)
	}
}

func (p *Piece) ReadAt(b []byte, off int64) (n int, err error) {
	if p.dPiece != nil {
		return p.dPiece.ReadAt(b, off)
	} else {
		return p.mPiece.ReadAt(b, off)
	}
}

func (p *Piece) MarkComplete() error {
	p.Complete = true
	p.unverified.Store(false)
	return nil
}

func (p *Piece) MarkNotComplete() error {
	p.Complete = false
	p.unverified.Store(false)
	return nil
}

func (p *Piece) Completion() storage.Completion {
	return storage.Completion{
		Complete: p.Complete,
		Ok:       !p.unverified.Load(),
	}
}

func (p *Piece) Release() {
	if p.dPiece != nil {
		p.dPiece.Release()
	} else {
		p.mPiece.Release()
	}
	// The client must learn the data is gone so it does not report the piece,
	// or the chunks of an incomplete one, as available; the priority reset is
	// normally a no-op here because clearPriority already covered every piece
	// outside the reader windows.
	p.cache.dropPriority(p.Id)
	p.cache.torrent.Piece(p.Id).DataEvicted()
}
