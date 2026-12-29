package torrent

import (
	"math/rand"
	"testing"
	"time"

	pp "github.com/anacrolix/torrent/peer_protocol"
)

// measuredPeer is an unchoked peer without a request limit of its own.
func measuredPeer(t *testing.T) *connection {
	cn := chokeFixture(1)
	t.Cleanup(func() { stopChokeFixture(cn) })
	cn.PeerChoked = false
	cn.PeerMaxRequests = 10000
	cn.t.duplicateRequestTimeout = time.Second
	cn.pipeline.full = true
	return cn
}

// simulatePeer requests from a peer with a fixed round trip and transfer rate in chunks per second,
// and tops up the requests when half of them are answered. It returns when the simulation ended and
// how much of the peer's capacity was used in its last quarter.
func simulatePeer(cn *connection, start time.Time, roundTrip time.Duration, rate float64, lasting time.Duration) (time.Time, float64) {
	type inFlight struct {
		sent    sentRequest
		arrival time.Time
	}
	var queue []inFlight
	perChunk := time.Duration(float64(time.Second) / rate)
	linkFree := start
	now := start
	lowWater, lateChunks := 0, 0
	measureFrom := start.Add(lasting * 3 / 4)
	for now.Before(start.Add(lasting)) {
		if len(queue) <= lowWater {
			for len(queue) < cn.nominalMaxRequests() {
				arrival := now.Add(roundTrip)
				if arrival.Before(linkFree) {
					arrival = linkFree
				}
				linkFree = arrival.Add(perChunk)
				queue = append(queue, inFlight{cn.pipeline.sent(now, len(queue)), linkFree})
			}
			lowWater = len(queue) / 2
		}
		now = queue[0].arrival
		cn.pipeline.received(queue[0].sent, now)
		queue = queue[1:]
		if now.After(measureFrom) {
			lateChunks++
		}
	}
	return now, float64(lateChunks) / now.Sub(measureFrom).Seconds() / rate
}

func TestPipelineUsesTheCapacityOfDistantPeers(t *testing.T) {
	for _, roundTrip := range []time.Duration{20, 200, 400, 700, 1000, 1500} {
		for _, rate := range []float64{25, 80, 600} {
			_, used := simulatePeer(measuredPeer(t), time.Now(), roundTrip*time.Millisecond, rate, 60*time.Second)
			if used < 0.7 {
				t.Errorf("%d ms away, %v chunks/s: only %.0f%% used", int(roundTrip), rate, used*100)
			}
		}
	}
}

func TestPipelineIsAnsweredBeforeTimeout(t *testing.T) {
	for _, roundTrip := range []time.Duration{50, 100, 400, 1000} {
		for _, rate := range []float64{3, 30, 300, 3000} {
			cn := measuredPeer(t)
			simulatePeer(cn, time.Now(), roundTrip*time.Millisecond, rate, 20*time.Second)
			size := cn.nominalMaxRequests()
			if size > minPipelineRequests && float64(size)/rate > cn.requestTimeout().Seconds() {
				t.Errorf("%d ms away, %v chunks/s: %d requests take longer than %v", int(roundTrip), rate, size, cn.requestTimeout())
			}
		}
	}
}

func TestNearPeersKeepTheUsualTimeout(t *testing.T) {
	for _, rate := range []float64{0.6, 1, 2, 3, 10, 100} {
		cn := measuredPeer(t)
		simulatePeer(cn, time.Now(), 100*time.Millisecond, rate, 30*time.Second)
		if timeout := cn.requestTimeout(); timeout != time.Second {
			t.Errorf("chunks of a peer with %v chunks/s wait %v before another peer is asked", rate, timeout)
		}
	}
}

func TestDistantPeersGetMoreTime(t *testing.T) {
	cn := measuredPeer(t)
	simulatePeer(cn, time.Now(), time.Second, 25, 30*time.Second)
	if timeout := cn.requestTimeout(); timeout < 2*time.Second {
		t.Fatalf("chunks of a peer one second away are requested twice after %v", timeout)
	}
	addPeers := func(choked bool) {
		for range maxSourcesForDistantTimeout {
			peer := &connection{t: cn.t, PeerChoked: choked}
			peer.pieceRequestOrder.Set(0, 0)
			cn.t.conns[peer] = struct{}{}
		}
	}
	addPeers(true)
	if timeout := cn.requestTimeout(); timeout < 2*time.Second {
		t.Fatalf("peers that send nothing reduced the time to %v", timeout)
	}
	addPeers(false)
	if timeout := cn.requestTimeout(); timeout != time.Second {
		t.Fatalf("with many sources, chunks wait %v before another one is asked", timeout)
	}
}

func TestPipelineDoesNotDependOnAnswerOrder(t *testing.T) {
	const roundTrip, rate = 120 * time.Millisecond, 60
	cn := measuredPeer(t)
	p := &cn.pipeline
	now := time.Now()
	outstanding := []sentRequest{p.sent(now, 0)}
	random := rand.New(rand.NewSource(1))
	now = now.Add(roundTrip)
	for range 20 * rate {
		for len(outstanding) < cn.nominalMaxRequests() {
			outstanding = append(outstanding, p.sent(now, len(outstanding)))
		}
		now = now.Add(time.Second / rate)
		next := random.Intn(len(outstanding))
		p.received(outstanding[next], now)
		outstanding = append(outstanding[:next], outstanding[next+1:]...)
	}
	if seconds := float64(cn.nominalMaxRequests()) / rate; seconds > cn.requestTimeout().Seconds() {
		t.Fatalf("a peer that answers in random order holds requests for %.1f seconds", seconds)
	}
}

func TestPipelineKeepsMinimumForSlowPeer(t *testing.T) {
	cn := measuredPeer(t)
	if size := cn.nominalMaxRequests(); size != minPipelineRequests {
		t.Fatalf("got %d requests for a peer of unknown speed", size)
	}
	simulatePeer(cn, time.Now(), 100*time.Millisecond, 3, 10*time.Second)
	if size := cn.nominalMaxRequests(); size != minPipelineRequests {
		t.Fatalf("got %d requests for a slow peer", size)
	}
}

func TestSlowPeerIsNotOverestimatedAfterBurst(t *testing.T) {
	// Three chunks per second, with some of them delayed until the next one.
	arrivals := []time.Duration{810, 810, 1290, 1950, 1950, 2280, 2610, 3270, 3270, 3600}
	cn := measuredPeer(t)
	p := &cn.pipeline
	start := time.Now()
	outstanding := []sentRequest{p.sent(start, 0), p.sent(start, 1)}
	for i, arrival := range arrivals {
		now := start.Add(arrival * time.Millisecond)
		p.received(outstanding[0], now)
		outstanding = append(outstanding[1:], p.sent(now, 1))
		// The first two chunks come together, as they would from a distant peer. The next one tells.
		if size := cn.nominalMaxRequests(); i >= 2 && size != minPipelineRequests {
			t.Errorf("got %d requests after %d ms", size, int(arrival))
		}
	}
}

func TestPipelineSurvivesIdlePlayback(t *testing.T) {
	const roundTrip = 100 * time.Millisecond
	cn := measuredPeer(t)
	now, _ := simulatePeer(cn, time.Now(), roundTrip, 600, 3*time.Second)
	before := cn.nominalMaxRequests()
	cn.pipeline.full = false
	for range 600 {
		now = now.Add(time.Second)
		cn.pipeline.received(cn.pipeline.sent(now, 0), now.Add(2*roundTrip))
	}
	if after := cn.nominalMaxRequests(); after < before {
		t.Fatalf("pipeline fell from %d to %d while there was nothing to request", before, after)
	}
}

func TestPipelineShrinksWhenPeerSlowsDown(t *testing.T) {
	cn := measuredPeer(t)
	now, _ := simulatePeer(cn, time.Now(), 100*time.Millisecond, 600, 3*time.Second)
	fast := cn.nominalMaxRequests()
	simulatePeer(cn, now, 100*time.Millisecond, 30, 15*time.Second)
	if slow := cn.nominalMaxRequests(); slow > fast/5 {
		t.Fatalf("pipeline only went from %d to %d for a peer that became 20 times slower", fast, slow)
	}
}

func TestFillingRequestsMarksPipelineFull(t *testing.T) {
	cn := chokeFixture(2)
	defer stopChokeFixture(cn)
	cn.PeerChoked = false
	discard := func(pp.Message) bool { return true }

	cn.fillWriteBuffer(discard)
	if len(cn.requests) != minPipelineRequests || !cn.pipeline.full {
		t.Fatalf("made %d requests to a new peer, full %v", len(cn.requests), cn.pipeline.full)
	}
	earlier := cn.pipeline.sent(time.Now().Add(-100*time.Millisecond), 2)
	for range 3 {
		cn.pipeline.received(earlier, time.Now())
	}
	cn.requestsLowWater = len(cn.requests)
	cn.fillWriteBuffer(discard)
	if int64(len(cn.requests)) != int64(cn.nominalMaxRequests()) || len(cn.requests) <= minPipelineRequests {
		t.Fatalf("made %d requests to a measured peer, the limit is %d", len(cn.requests), cn.nominalMaxRequests())
	}

	cn.t.pendingPieces.Clear()
	cn.pieceRequestOrder.Clear()
	cn.requestsLowWater = len(cn.requests)
	cn.fillWriteBuffer(discard)
	if cn.pipeline.full {
		t.Fatal("pipeline counts as full with nothing left to request")
	}
}
