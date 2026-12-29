package torrent

import (
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

type emptyStorage struct{ evictedStorage }

func (emptyStorage) OpenTorrent(*metainfo.Info, metainfo.Hash) (storage.TorrentImpl, error) {
	return evictedStorage{}, nil
}

func TestClosingReaderEndsWaitingRead(t *testing.T) {
	cl, _ := fallbackClient(t, EncryptionPolicy{})
	info := bencode.MustMarshal(metainfo.Info{Name: "video", PieceLength: 1 << 20, Length: 1 << 20, Pieces: make([]byte, 20)})
	tor, _, err := cl.AddTorrentSpec(&TorrentSpec{InfoHash: metainfo.HashBytes(info), InfoBytes: info, Storage: emptyStorage{}})
	if err != nil {
		t.Fatal(err)
	}
	reader := tor.NewReader()
	readEnded := make(chan error, 1)
	go func() {
		_, err := reader.Read(make([]byte, 10))
		readEnded <- err
	}()
	select {
	case err := <-readEnded:
		t.Fatalf("read ended without data: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	reader.Close()
	reader.Close()
	select {
	case err := <-readEnded:
		if err == nil {
			t.Fatal("read of a closed reader succeeded")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("read still waits after its reader was closed")
	}
}
