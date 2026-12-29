package torrent

import (
	"time"
)

const (
	// Requests kept with a peer before its speed is known, and with peers too slow to need more.
	minPipelineRequests = 2
	// Queueing allowed on top of the round trips to the peer, to ride out latency spikes.
	pipelineHeadroom = 250 * time.Millisecond
	// The longest time a distant peer gets to answer, however far away it is.
	maxDistantRequestTimeout = 4 * time.Second
	// Distant peers only get that time when this many peers or fewer can send wanted pieces.
	maxSourcesForDistantTimeout = 6
	// How long the best measured delivery rate stays in use once the peer delivers less.
	pipelineRateWindow = time.Second
)

// requestPipeline decides how many requests to keep outstanding with a peer. Too few leave the
// connection idle for part of every round trip, too many delay what a reader needs after a seek.
//
// It tracks what the peer delivers now, not an average over the connection's life: playback keeps
// connections idle most of the time, and an average that includes the idle time would keep the
// pipeline almost empty when a seek needs the full speed.
type requestPipeline struct {
	// Chunks received over the life of the connection.
	delivered int
	// The shortest time between sending a request and receiving its chunk.
	minLatency time.Duration
	// The best delivery rates of the current and the previous window, in chunks per second.
	rate, previousRate float64
	windowStart        time.Time
	lastReceived       time.Time
	// There were more chunks to request than the pipeline had room for.
	full bool
}

type sentRequest struct {
	at time.Time
	// Chunks received before the request was sent.
	delivered int
	// Outstanding requests when this one was sent, including itself.
	queued int
}

func (p *requestPipeline) sent(now time.Time, alreadyOutstanding int) sentRequest {
	return sentRequest{at: now, delivered: p.delivered, queued: alreadyOutstanding + 1}
}

// received records the chunk for a request. The rate is what was delivered while the request was
// outstanding, but no more than was queued with it, as peers may answer in any order. Lower rates
// only replace a higher one when the pipeline was full, otherwise they show the lack of requests
// and not the speed of the peer.
//
// A chunk right behind the previous one shows a distant peer, which can take more requests. When
// chunks come one by one the peer is slow. Then the first chunk isn't counted, because it may have
// been mostly transferred before: a slow peer with one request too many makes readers wait.
func (p *requestPipeline) received(r sentRequest, now time.Time) {
	p.delivered++
	latency := now.Sub(r.at)
	if latency < time.Millisecond {
		latency = time.Millisecond
	}
	if p.minLatency == 0 || latency < p.minLatency {
		p.minLatency = latency
	}
	if p.full && now.Sub(p.windowStart) >= pipelineRateWindow {
		p.previousRate, p.rate = p.rate, 0
		p.windowStart = now
	}
	delivered := p.delivered - r.delivered
	if delivered > r.queued {
		delivered = r.queued
	}
	if now.Sub(p.lastReceived) > latency/4 {
		delivered--
	}
	p.lastReceived = now
	rate := float64(delivered) / latency.Seconds()
	if rate > p.rate {
		p.rate = rate
	}
}

// size returns the number of requests to keep outstanding, such that the last of them is answered
// within maxWait.
func (p *requestPipeline) size(maxWait time.Duration) int64 {
	wait := 2*p.minLatency + pipelineHeadroom
	if wait > maxWait {
		wait = maxWait
	}
	return max(minPipelineRequests, int64(p.bestRate()*wait.Seconds()))
}

func (p *requestPipeline) bestRate() float64 {
	if p.previousRate > p.rate {
		return p.previousRate
	}
	return p.rate
}

// isDistant tells a distant peer from a slow one, as both take long to answer. A slow peer spends
// that time on sending the one chunk, a distant peer delivers others meanwhile.
func (p *requestPipeline) isDistant() bool {
	return p.bestRate()*p.minLatency.Seconds() >= 1.5
}
