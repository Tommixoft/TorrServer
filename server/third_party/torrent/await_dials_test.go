package torrent

import (
	"net"
	"testing"
	"testing/synctest"
	"time"
)

type dialTestConn struct {
	net.Conn
	closed bool
}

func (c *dialTestConn) Close() error {
	c.closed = true
	return nil
}

func dialAfter(results chan<- dialResult, delay time.Duration, network string, conn net.Conn) {
	go func() {
		time.Sleep(delay)
		results <- dialResult{Conn: conn, Network: network}
	}()
}

func TestTcpWinsOverEarlierUtp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := make(chan dialResult)
		utp, tcp := &dialTestConn{}, &dialTestConn{}
		dialAfter(results, 50*time.Millisecond, "udp", utp)
		dialAfter(results, 90*time.Millisecond, "tcp", tcp)
		got, left := awaitDials(results, 2, 1)
		if got.Conn != net.Conn(tcp) || left != 0 {
			t.Fatalf("got %v over %q with %d dials left", got.Conn, got.Network, left)
		}
		if !utp.closed {
			t.Fatal("the unused uTP connection stayed open")
		}
	})
}

func TestUtpIsUsedAsSoonAsTcpFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := make(chan dialResult)
		utp := &dialTestConn{}
		dialAfter(results, 50*time.Millisecond, "udp", utp)
		dialAfter(results, 60*time.Millisecond, "tcp", nil)
		start := time.Now()
		got, left := awaitDials(results, 2, 1)
		if got.Conn != net.Conn(utp) || left != 0 || utp.closed {
			t.Fatalf("got %v over %q with %d dials left", got.Conn, got.Network, left)
		}
		if waited := time.Since(start); waited != 60*time.Millisecond {
			t.Fatalf("waited %v", waited)
		}
	})
}

func TestUtpIsUsedWhenTcpHangs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := make(chan dialResult, 1)
		utp := &dialTestConn{}
		dialAfter(results, 50*time.Millisecond, "udp", utp)
		dialAfter(results, time.Minute, "tcp", nil)
		start := time.Now()
		got, left := awaitDials(results, 2, 1)
		if got.Conn != net.Conn(utp) || left != 1 || utp.closed {
			t.Errorf("got %v over %q with %d dials left", got.Conn, got.Network, left)
		}
		if waited := time.Since(start); waited != 50*time.Millisecond+tcpDialGrace {
			t.Errorf("waited %v", waited)
		}
		<-results
	})
}

func TestUtpDoesNotWaitWithoutTcp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := make(chan dialResult)
		utp := &dialTestConn{}
		dialAfter(results, 50*time.Millisecond, "udp", utp)
		start := time.Now()
		got, _ := awaitDials(results, 1, 0)
		if got.Conn != net.Conn(utp) || time.Since(start) != 50*time.Millisecond {
			t.Fatalf("got %v after %v", got.Conn, time.Since(start))
		}
	})
}

func TestNoConnectionWhenAllDialsFail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := make(chan dialResult)
		dialAfter(results, 10*time.Millisecond, "udp", nil)
		dialAfter(results, 20*time.Millisecond, "tcp", nil)
		if got, left := awaitDials(results, 2, 1); got.Conn != nil || left != 0 {
			t.Fatalf("got %v with %d dials left", got.Conn, left)
		}
	})
}
