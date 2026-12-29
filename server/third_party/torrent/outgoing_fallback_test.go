package torrent

import (
	"expvar"
	"io"
	"net"
	"testing"
	"time"

	"github.com/anacrolix/torrent/metainfo"
	pp "github.com/anacrolix/torrent/peer_protocol"
)

func fallbackClient(t *testing.T, policy EncryptionPolicy) (*Client, *Torrent) {
	cfg := NewDefaultClientConfig()
	cfg.ListenHost = func(string) string { return "127.0.0.1" }
	cfg.ListenPort = 0
	cfg.NoDHT = true
	cfg.EncryptionPolicy = policy
	cfg.NominalDialTimeout = 2 * time.Second
	cfg.MinDialTimeout = 2 * time.Second
	cfg.DisableIPv6 = true
	cfg.NoDefaultPortForwarding = true
	cfg.DefaultStorage = badStorage{}
	cl, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cl.Close)
	tor, _ := cl.AddTorrentInfoHash(metainfo.Hash{1})
	return cl, tor
}

// answerPlaintext does the BitTorrent handshake with a client that starts with a plaintext header,
// and hangs up on any other.
func answerPlaintext(conn net.Conn) {
	header := make([]byte, 68)
	if _, err := io.ReadFull(conn, header[:len(pp.Protocol)]); err != nil || string(header[:len(pp.Protocol)]) != pp.Protocol {
		conn.Close()
		return
	}
	if _, err := io.ReadFull(conn, header[len(pp.Protocol):]); err != nil {
		conn.Close()
		return
	}
	copy(header[48:], "-XX0000-aseeder00000")
	conn.Write(header)
}

func serve(t *testing.T, l net.Listener, handle func(net.Conn)) {
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go handle(conn)
		}
	}()
}

func listenOnBoth(t *testing.T) (net.Listener, utpSocket, IpPort) {
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	utp, err := NewUtpSocket("udp4", tcp.Addr().String(), nil)
	if err != nil {
		t.Skip("port is not free for UDP:", err)
	}
	t.Cleanup(func() { utp.Close() })
	return tcp, utp, IpPort{IP: net.IPv4(127, 0, 0, 1), Port: uint16(tcp.Addr().(*net.TCPAddr).Port)}
}

func TestSeederWithoutEncryptionIsConnected(t *testing.T) {
	cl, tor := fallbackClient(t, EncryptionPolicy{})
	tcp, _, addr := listenOnBoth(t)
	serve(t, tcp, answerPlaintext)
	c, err := cl.establishOutgoingConn(tor, addr)
	if c == nil {
		t.Fatalf("no connection to a seeder that only accepts plaintext: %v", err)
	}
	c.conn.Close()
}

// serveOverUtpOnly makes the client answer itself over uTP, and hang up on TCP.
func serveOverUtpOnly(t *testing.T, cl *Client) IpPort {
	tcp, utp, addr := listenOnBoth(t)
	serve(t, tcp, func(conn net.Conn) { conn.Close() })
	go func() {
		for {
			conn, err := utp.Accept()
			if err != nil {
				return
			}
			go cl.incomingConnection(conn)
		}
	}()
	return addr
}

func TestSeederThatOnlyWorksOverUtpIsConnected(t *testing.T) {
	for _, policy := range []EncryptionPolicy{{}, {ForceEncryption: true}} {
		cl, tor := fallbackClient(t, policy)
		c, err := cl.establishOutgoingConn(tor, serveOverUtpOnly(t, cl))
		if c == nil {
			t.Fatalf("%+v: no connection to a seeder that hangs up on TCP: %v", policy, err)
		}
		if !c.utp() {
			t.Fatalf("%+v: connected over %s", policy, c.network)
		}
		c.conn.Close()
	}
}

func TestUtpOnlyAttemptsLeaveSlotsToWaitingPeers(t *testing.T) {
	_, tor := fallbackClient(t, EncryptionPolicy{})
	for range maxUtpOnlyDials + 1 {
		if !tor.beginUtpOnlyDial() {
			t.Fatal("attempts are limited while no peer waits")
		}
	}
	tor.peers.Add(Peer{IP: net.IPv4(127, 0, 0, 1), Port: 1})
	if tor.beginUtpOnlyDial() {
		t.Fatal("attempts are not limited while a peer waits")
	}
	tor.endUtpOnlyDial()
	tor.endUtpOnlyDial()
	if !tor.beginUtpOnlyDial() {
		t.Fatal("a finished attempt did not make room for another")
	}
}

func TestUnreachablePeerIsDialedOnce(t *testing.T) {
	cl, tor := fallbackClient(t, EncryptionPolicy{})
	tcp, utp, addr := listenOnBoth(t)
	tcp.Close()
	utp.Close()
	unsuccessfulDials := func() int64 {
		count, _ := torrent.Get("unsuccessful dials").(*expvar.Int)
		if count == nil {
			return 0
		}
		return count.Value()
	}
	before := unsuccessfulDials()
	if c, _ := cl.establishOutgoingConn(tor, addr); c != nil {
		t.Fatal("connected to a closed port")
	}
	if dials := unsuccessfulDials() - before; dials > 2 {
		t.Fatalf("made %d dials over 2 networks", dials)
	}
}
