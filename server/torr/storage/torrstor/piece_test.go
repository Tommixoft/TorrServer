package torrstor

import (
	"bytes"
	"testing"
	"time"

	"github.com/anacrolix/torrent/metainfo"

	"server/settings"
)

func TestPiecesKeepTheirStorageWhenDiskSettingChanges(t *testing.T) {
	previous := settings.BTsets
	t.Cleanup(func() { settings.BTsets = previous })
	data := []byte("chunk")

	for _, startOnDisk := range []bool{false, true} {
		dir := t.TempDir()
		settings.BTsets = &settings.BTSets{UseDisk: startOnDisk, TorrentsSavePath: dir}
		cache := NewCache(1<<20, NewStorage(1<<20))
		info := testInfo()
		cache.Init(info, metainfo.Hash{1})
		// Keeps the cleanup that a write starts in the background out of this test.
		cache.lastClean.Store(time.Now().Add(time.Hour).UnixMilli())

		settings.BTsets = &settings.BTSets{UseDisk: !startOnDisk, TorrentsSavePath: dir}
		piece := cache.Piece(info.Piece(0))
		if _, err := piece.WriteAt(data, 0); err != nil {
			t.Fatalf("started on disk %v: write: %v", startOnDisk, err)
		}
		got := make([]byte, len(data))
		if _, err := piece.ReadAt(got, 0); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("started on disk %v: read %q, %v", startOnDisk, got, err)
		}
		cache.Close()
	}
}

func TestPieceLeftOnDiskIsNotTrustedUntilVerified(t *testing.T) {
	info := testInfo()
	info.Length -= 100
	lastPiece := info.NumPieces() - 1

	for _, test := range []struct {
		name            string
		piece           int
		offset, size    int64
		needsVerifying  bool
		verifiedCorrect bool
	}{
		{"only the last chunk arrived", 0, info.PieceLength - 24, 24, true, false},
		{"all chunks arrived", 1, 0, info.PieceLength, true, true},
		{"the last chunk is missing", 2, 0, info.PieceLength - 24, false, false},
		{"shorter last piece of the torrent", lastPiece, 0, info.PieceLength - 100, true, true},
		{"nothing arrived", 3, 0, 0, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			previous := settings.BTsets
			t.Cleanup(func() { settings.BTsets = previous })
			settings.BTsets = &settings.BTSets{UseDisk: true, TorrentsSavePath: t.TempDir()}
			open := func() *Cache {
				cache := NewCache(1<<20, NewStorage(1<<20))
				cache.Init(info, metainfo.Hash{1})
				cache.lastClean.Store(time.Now().Add(time.Hour).UnixMilli())
				return cache
			}
			if test.size > 0 {
				if _, err := open().Piece(info.Piece(test.piece)).WriteAt(make([]byte, test.size), test.offset); err != nil {
					t.Fatal(err)
				}
			}

			piece := open().Piece(info.Piece(test.piece))
			completion := piece.Completion()
			if completion.Complete || completion.Ok == test.needsVerifying {
				t.Fatalf("after reopening: %+v", completion)
			}
			if !test.needsVerifying {
				return
			}
			if test.verifiedCorrect {
				piece.MarkComplete()
			} else {
				piece.MarkNotComplete()
			}
			if completion = piece.Completion(); !completion.Ok || completion.Complete != test.verifiedCorrect {
				t.Fatalf("after verifying: %+v", completion)
			}
		})
	}
}
