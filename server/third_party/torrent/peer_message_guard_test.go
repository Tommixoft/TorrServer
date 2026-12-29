package torrent

import (
	"bytes"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	pp "github.com/anacrolix/torrent/peer_protocol"
	"golang.org/x/time/rate"
)

const testUploadBurst = 128 << 10

func uploadingFixture(t *testing.T) *connection {
	cn := chokeFixture(2)
	t.Cleanup(func() { stopChokeFixture(cn) })
	cn.t.cl.extensionBytes = defaultPeerExtensionBytes()
	cn.t.cl.config.UploadRateLimiter = rate.NewLimiter(testUploadBurst, testUploadBurst)
	cn.t.completedPieces.Add(0)
	cn.PeerExtensionBytes = defaultPeerExtensionBytes()
	cn.Choked = false
	cn.writeBuffer = new(bytes.Buffer)
	return cn
}

func TestRequestAboveUploadBurstIsRejected(t *testing.T) {
	cn := uploadingFixture(t)
	if err := cn.onReadRequest(newRequest(0, 0, testUploadBurst+1)); err != nil {
		t.Fatal(err)
	}
	if len(cn.PeerRequests) != 0 {
		t.Fatal("request was queued, the upload rate limiter can never grant it")
	}
	if cn.writeBuffer.Len() == 0 {
		t.Fatal("peer was not told about the rejection")
	}
}

func TestRequestWithinUploadBurstIsQueued(t *testing.T) {
	cn := uploadingFixture(t)
	if err := cn.onReadRequest(newRequest(0, 0, testUploadBurst)); err != nil {
		t.Fatal(err)
	}
	if len(cn.PeerRequests) != 1 {
		t.Fatal("request was not queued")
	}
}

func TestRequestOverflowingPieceOffsetIsAnError(t *testing.T) {
	cn := uploadingFixture(t)
	if err := cn.onReadRequest(newRequest(0, 1, ^pp.Integer(0))); err == nil {
		t.Fatal("request past the end of the piece was accepted")
	}
}

func TestRequestBeforeInfoIsNotQueued(t *testing.T) {
	cn := uploadingFixture(t)
	cn.t.info = nil
	if err := cn.onReadRequest(newRequest(0, 0, defaultChunkSize)); err != nil {
		t.Fatal(err)
	}
	if len(cn.PeerRequests) != 0 {
		t.Fatal("request was queued without knowing the pieces")
	}
}

func TestMetadataPieceOutOfRange(t *testing.T) {
	// The last ones overflow when multiplied by the size of a metadata piece on 32 and 64 bits.
	for _, piece := range []int64{-1, 1, 1 << 17, 1 << 49} {
		if int64(int(piece)) != piece {
			continue
		}
		message := func(msgType int) []byte {
			return bencode.MustMarshal(map[string]int{"msg_type": msgType, "piece": int(piece)})
		}
		cn := uploadingFixture(t)
		cn.t.metadataBytes = make([]byte, defaultChunkSize)

		if err := cn.t.cl.gotMetadataExtensionMsg(message(pp.RequestMetadataExtensionMsgType), cn.t, cn); err != nil {
			t.Errorf("request for piece %d: %v", piece, err)
		}
		if !bytes.Contains(cn.writeBuffer.Bytes(), message(pp.RejectMetadataExtensionMsgType)) {
			t.Errorf("request for piece %d was not rejected", piece)
		}
		if err := cn.t.cl.gotMetadataExtensionMsg(message(pp.DataMetadataExtensionMsgType), cn.t, cn); err == nil {
			t.Errorf("piece %d that was never requested was accepted", piece)
		}
	}
}
