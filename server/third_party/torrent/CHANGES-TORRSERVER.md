# Changes to this copy

Based on [github.com/tsynik/torrent](https://github.com/tsynik/torrent) v1.2.35 (MPL-2.0, see `LICENSE`).

- `request_pipeline.go`, `connection.go`: the number of outstanding requests to a peer follows its
  current delivery rate and latency, not its average over the life of the connection. When at most 6
  peers can send wanted pieces, those more than 500 ms away get longer than the usual second before a
  chunk is requested from others too.
- `client.go`: outgoing connections prefer TCP. A uTP connection is used when TCP fails, or doesn't
  connect within 500 ms after uTP did. Incoming uTP connections are accepted as before.
- `client.go`, `torrent.go`: a peer that hangs up on the encrypted header is tried with the plaintext
  one, and over uTP alone when both fail over TCP. A peer that can't be dialed at all isn't dialed a
  second time.
- `reader.go`: closing a reader ends a Read that waits for data.
- `connection.go`, `client.go`, `torrent.go`, `bencode/decode.go`: peers can't crash the client with
  requests larger than the upload limiter's burst, requests before the torrent info, metadata piece
  numbers out of range, or strings with a false length.
- `initial_check.go`, `torrent.go`: pieces whose completion storage doesn't know are checked in turn
  when they get a priority of at least High, not all at once when the torrent is opened. Without such a
  priority they are neither checked nor downloaded, so `DownloadAll` and the like don't work on them.
- `initial_check.go`, `torrent.go`: closing a torrent ends its running hash checks.
- `piece.go`: `Piece.DataEvicted` forgets the received chunks of a piece that storage dropped.
