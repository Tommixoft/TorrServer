package torrstor

import (
	"bytes"
	"crypto/sha1"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"server/settings"
)

// A disk cache from an earlier run has one good piece and one of full size with missing data.
func TestDamagedPieceFromEarlierRunIsNotPlayed(t *testing.T) {
	const pieceLength, goodPiece, damagedPiece = 64 << 10, 1, 2
	previous := settings.BTsets
	t.Cleanup(func() { settings.BTsets = previous })
	settings.BTsets = &settings.BTSets{UseDisk: true, TorrentsSavePath: t.TempDir(), ReaderReadAHead: 95, ConnectionsLimit: 5}

	pieceData := func(piece int) []byte { return bytes.Repeat([]byte{byte(piece + 1)}, pieceLength) }
	var hashes []byte
	for piece := range 4 {
		hash := sha1.Sum(pieceData(piece))
		hashes = append(hashes, hash[:]...)
	}
	info := bencode.MustMarshal(metainfo.Info{Name: "video.mkv", PieceLength: pieceLength, Length: 4 * pieceLength, Pieces: hashes})
	infoHash := metainfo.HashBytes(info)
	dir := filepath.Join(settings.BTsets.TorrentsSavePath, infoHash.HexString())
	if err := os.Mkdir(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	damaged := pieceData(damagedPiece)
	clear(damaged[pieceLength/2:])
	for piece, data := range map[int][]byte{goodPiece: pieceData(goodPiece), damagedPiece: damaged} {
		if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(piece)), data, 0o666); err != nil {
			t.Fatal(err)
		}
	}

	stor := NewStorage(1 << 20)
	config := torrent.NewDefaultClientConfig()
	config.ListenHost = func(string) string { return "127.0.0.1" }
	config.ListenPort = 0
	config.NoDHT, config.DisableIPv6, config.NoDefaultPortForwarding = true, true, true
	config.DefaultStorage = stor
	client, err := torrent.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	tor, _, err := client.AddTorrentSpec(&torrent.TorrentSpec{InfoHash: infoHash, InfoBytes: info})
	if err != nil {
		t.Fatal(err)
	}
	cache := stor.GetCache(infoHash)
	cache.lastClean.Store(time.Now().Add(time.Hour).UnixMilli())
	cache.SetTorrent(tor)
	reader := cache.NewReader(tor.Files()[0])
	reader.SetResponsive()

	reader.Seek(goodPiece*pieceLength, io.SeekStart)
	got := make([]byte, pieceLength)
	if _, err := io.ReadFull(reader, got); err != nil || !bytes.Equal(got, pieceData(goodPiece)) {
		t.Fatalf("good piece from the earlier run was not played: %v", err)
	}

	reader.Seek(damagedPiece*pieceLength, io.SeekStart)
	played := make(chan int, 1)
	go func() {
		n, _ := reader.Read(got)
		played <- n
	}()
	select {
	case n := <-played:
		t.Fatalf("%d bytes of the damaged piece were played", n)
	case <-time.After(500 * time.Millisecond):
	}
	tor.Drop()
	if n := <-played; n != 0 {
		t.Fatalf("%d bytes were played on closing", n)
	}
}
