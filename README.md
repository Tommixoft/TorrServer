<p align="center">
  <img src="web/public/logo.png" alt="TorrServer" width="160">
</p>

<p align="center">
  Torrent streaming server, a fork of <a href="https://github.com/YouROK/TorrServer">YouROK/TorrServer</a> focused on faster and more stable streaming.
  <br/>
  <br/>
  <a href="https://github.com/Tommixoft/TorrServer/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Tommixoft/TorrServer?label=release"/></a>
  <a href="https://github.com/Tommixoft/TorrServer/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/Tommixoft/TorrServer/total"/></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/Tommixoft/TorrServer"/></a>
  <a href="server/go.mod"><img alt="Go version" src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2FTommixoft%2FTorrServer%2Fmaster%2Fserver%2Fgo.mod&search=toolchain%20go(%5B0-9.%5D%2B)&replace=%241&label=Go&color=00ADD8"/></a>
  <a href="https://github.com/Tommixoft/TorrServer/actions/workflows/docker_image.yml"><img alt="Docker build" src="https://img.shields.io/github/actions/workflow/status/Tommixoft/TorrServer/docker_image.yml?branch=master&label=docker&logo=github"/></a>
  <a href="https://github.com/Tommixoft/TorrServer/commits/master"><img alt="Last commit" src="https://img.shields.io/github/last-commit/Tommixoft/TorrServer"/></a>
</p>

## Introduction

TorrServer lets you watch torrents without downloading them first. It caches the parts being played and serves them over HTTP to any player. The cache size can be set to suit the device and the connection.

This fork is based on the original **MatriX.144.1** and has its own version numbers, such as `MatriX.301-Tommix`.

## What is different in this fork

- **Playback:** fixes for corrupted video after seeking, incomplete pieces played from the disk cache, and playback that froze after a long stall.
- **Speed:** requests to each peer follow its current speed and latency, TCP is preferred over uTP, and peers that reject an encrypted handshake are retried without encryption.
- **Peers:** the default connection limit is 40 instead of 25, and the search for new peers keeps running during playback.
- **Upload:** seeding is on unless uploading is disabled in the settings, because it keeps peers connected. Without an upload limit of your own it is capped at 128 KB/s.
- **One torrent at a time:** starting playback or preload closes the other active torrents to free memory and connections. Saved torrents stay in the list.
- **Memory:** cache buffers are reused, and several leaks are fixed.
- **Stability:** malformed messages from peers no longer crash the server.
- **Builds:** Go 1.27.5 with updated libraries, and a workaround for 32-bit builds that [Android 8-10 kills at start](https://github.com/golang/go/issues/83366).

The torrent library is included in this repository. Its changes are listed in [CHANGES-TORRSERVER.md](server/third_party/torrent/CHANGES-TORRSERVER.md).

## Features

- Streaming with a memory or disk cache
- Local and remote server
- Web interface for any modern browser
- HTTP API for other apps
- Torznab search (Jackett, Prowlarr, and similar indexer managers)
- Optional DLNA server, WebDAV and FUSE mount
- Optional [Telegram bot](server/tgbot/README.md)
- Optional GStreamer HLS remuxing and transcoding (`gst` builds)

## Getting Started

### Download

Get the file for your device from the [latest release](https://github.com/Tommixoft/TorrServer/releases/latest):

| Device | File |
| --- | --- |
| Windows 64-bit | `TorrServer-windows-amd64.exe` |
| Windows 32-bit | `TorrServer-windows-386.exe` |
| Linux 64-bit PC or server | `TorrServer-linux-amd64` |
| Linux 32-bit PC | `TorrServer-linux-386` |
| Linux ARM 64-bit | `TorrServer-linux-arm64` |
| Linux ARMv7 | `TorrServer-linux-arm7` |
| Older Linux ARM (v5, v6) | `TorrServer-linux-arm5` |
| macOS, Apple silicon | `TorrServer-darwin-arm64` |
| macOS, Intel | `TorrServer-darwin-amd64` |
| Android | `TorrServer-android-arm7`, `-arm64`, `-386` or `-amd64` |

The release also has AppImages for Linux, `TorrServer-gst-*` files with [GStreamer](#gstreamer), and builds for FreeBSD, MIPS and RISC-V. The Android files are server programs for the [TorrServe app](#android-and-android-tv) to use, not apps you can install.

On Windows, run the file. On Linux and macOS, make it executable first:

```bash
curl -fLO https://github.com/Tommixoft/TorrServer/releases/latest/download/TorrServer-linux-amd64
chmod +x TorrServer-linux-amd64
./TorrServer-linux-amd64
```

Then open <http://127.0.0.1:8090> in a browser. The database and settings are kept in the folder the server is started from, unless `--path` is set.

### Android and Android TV

Download the TorrServe app from its [releases page](https://github.com/Tommixoft/TorrServe/releases) and install it. The app downloads this server, runs it on the device and offers updates for it. It can also use a server on another device in your network.

### Build from source

You need Git and [Go](https://go.dev/doc/install) 1.26.10 or newer. Go downloads 1.27.5 for the build when an older one is installed. The web interface is already included, so Node.js isn't needed.

**Linux and macOS**

```bash
git clone https://github.com/Tommixoft/TorrServer.git
cd TorrServer/server
CGO_ENABLED=0 go build -tags=nosqlite -trimpath -ldflags="-s -w -checklinkname=0" -o ../dist/TorrServer ./cmd
../dist/TorrServer
```

**Windows (PowerShell)**

```powershell
git clone https://github.com/Tommixoft/TorrServer.git
cd TorrServer\server
$env:CGO_ENABLED = "0"
go build -tags=nosqlite -trimpath -ldflags="-s -w -checklinkname=0" -o ..\dist\TorrServer.exe .\cmd
..\dist\TorrServer.exe
```

For other platforms, see [Development](#development).

### Install as a service

The install scripts download the latest release of this fork and set it up as a service.

**Linux with systemd**

```bash
curl -fsSLO https://raw.githubusercontent.com/Tommixoft/TorrServer/master/installTorrServerLinux.sh
sudo bash ./installTorrServerLinux.sh
```

**macOS**

```bash
curl -fsSLO https://raw.githubusercontent.com/Tommixoft/TorrServer/master/installTorrServerMac.sh
bash ./installTorrServerMac.sh
```

If the original TorrServer is already installed with its script, run this one with `--update`. It replaces the program with this fork and keeps the settings.

Without a command the script asks what to do. The commands are:

| Command | Description |
| --- | --- |
| `--install [VERSION]` | Install the latest version, or a specific one such as `300`. Doesn't replace an installed one, use `--update` for that |
| `--update` | Update to the latest version |
| `--check` | Check for a new version |
| `--down VERSION` | Go back to an older version |
| `--reconfigure` | Change settings such as port, authentication and read-only mode |
| `--change-user USER` | Run the service as `root` or `torrserver`, Linux only |
| `--remove` | Uninstall, including torrents and settings |
| `--help` | Show all commands |

Add `--gst` to install the [GStreamer](#gstreamer) build (amd64 and arm64 only), or `--silent` to use the defaults without questions.

To write the service yourself, start from [`torrserver.service`](torrserver.service).

### Docker

The image is published for amd64, arm64 and ARMv7. Run it with the settings and torrents kept in `~/ts`:

```bash
docker run -d --name torrserver --restart unless-stopped -v ~/ts:/opt/ts -p 8090:8090 ghcr.io/tommixoft/torrserver:latest
```

`latest` is the latest release, and each release also has its own tag, such as `MatriX.301-Tommix`.

#### Docker Compose

```yml
# docker-compose.yml
services:
  torrserver:
    image: ghcr.io/tommixoft/torrserver:latest
    container_name: torrserver
    network_mode: host    # needed for DLNA
    environment:
      TS_PORT: "8090"
      TS_DONTKILL: "1"
      TS_HTTPAUTH: "0"
    volumes:
      - ./ts:/opt/ts
    restart: unless-stopped
```

#### Environment variables

| Variable | Description |
| --- | --- |
| `TS_PORT` | Web server port, default `8090`. Change the `-p` mapping to match |
| `TS_IP` | Web server bind address |
| `TS_CONF_PATH` | Config directory, default `/opt/ts/config` |
| `TS_TORR_DIR` | Directory to autoload torrents from, default `/opt/ts/torrents` |
| `TS_LOG_PATH` | Server log file, default `/opt/ts/log` |
| `TS_WEB_LOG_PATH` | Web access log file |
| `TS_HTTPAUTH` | `1` enables authentication. Put `accs.db` in the config directory |
| `TS_SEARCH_WA_ENABLE` | `1` allows search without authentication |
| `TS_RDB` | `1` starts in read-only DB mode |
| `TS_DONTKILL` | `1` ignores stop signals |
| `TS_SSL_ENABLE` | `1` enables HTTPS |
| `TS_SSL_PORT` | HTTPS port |
| `TS_SSL_CERT_PATH`, `TS_SSL_KEY_PATH` | SSL certificate and key files |
| `TS_FORCE_HTTPS_ENABLE` | `1` redirects HTTP to HTTPS, needs `TS_SSL_ENABLE` |
| `TS_TORR_ADDR` | Torrent client address |
| `TS_PUBLIC_IPV4_ADDR`, `TS_PUBLIC_IPV6_ADDR` | Public IP addresses |
| `TS_PROXYURL`, `TS_PROXYMODE` | Proxy for BitTorrent traffic, same values as `--proxyurl` and `--proxymode` |
| `TS_MAX_SIZE` | Max allowed stream size in bytes |
| `TS_WEBDAV_ENABLE` | `1` enables WebDAV |
| `TS_TELEGRAM_TOKEN` | [Telegram bot](server/tgbot/README.md) token |
| `TS_FUSE_PATH` | FUSE mount path. Start the container with `--device /dev/fuse --cap-add SYS_ADMIN --security-opt apparmor=unconfined`. The last option is needed on systems with AppArmor, such as Ubuntu and Debian. If the mount fails, the container stops |

`TS_TELEGRAM_TOKEN` and `TS_FUSE_PATH` need the `MatriX.301-Tommix` image or newer.

#### Build the image yourself

```bash
git clone https://github.com/Tommixoft/TorrServer.git
cd TorrServer
docker build --build-arg VERSION=MatriX.301-Tommix -t torrserver .
```

On Windows, clone with `git clone -c core.autocrlf=false https://github.com/Tommixoft/TorrServer.git`. Otherwise Git can change the line endings of the start script, and the container stops with `/docker-entrypoint.sh: not found`.

Keep the `MatriX.<number>` form in `VERSION`, client apps read it to detect what the server supports.

### Smart TV (Media Station X)

1. Install **Media Station X** on the TV (see [platform support](https://msx.benzac.de/info/?tab=PlatformSupport)).
2. Open **Settings → Start Parameter → Setup**.
3. Enter the IP address and port of the server, for example `192.168.1.10:8090`.

## Server arguments

| Argument | Description |
| --- | --- |
| `--port`, `-p` | Web server port, default `8090` |
| `--ip`, `-i` | Web server bind address, can be repeated. Binds to all interfaces by default |
| `--ssl` | Enable HTTPS |
| `--sslport` | HTTPS port. Default is the saved one, or `8091` |
| `--sslcert`, `--sslkey` | SSL certificate and key files. Default is the saved ones, or a generated self-signed certificate |
| `--force-https` | Answer HTTP requests only with a redirect (307) to HTTPS. Needs `--ssl` |
| `--path`, `-d` | Database and config directory |
| `--logpath`, `-l` | Server log file |
| `--weblogpath`, `-w` | Web access log file |
| `--rdb`, `-r` | Start in read-only DB mode |
| `--httpauth`, `-a` | Require authentication on all requests |
| `--searchwa`, `-s` | Allow search without authentication |
| `--dontkill`, `-k` | Don't stop the server on a signal |
| `--ui`, `-u` | Open the web interface in a browser |
| `--torrentsdir`, `-t` | Autoload torrents from a directory |
| `--torrentaddr` | Torrent client address as `[IP]:PORT`, for example `:32000` |
| `--pubipv4`, `-4` | Public IPv4 address |
| `--pubipv6`, `-6` | Public IPv6 address |
| `--maxsize`, `-m` | Max allowed stream size in bytes |
| `--tgtoken`, `-T` | [Telegram bot](server/tgbot/README.md) token |
| `--fusepath`, `-f` | FUSE mount path |
| `--webdav` | Enable WebDAV |
| `--proxyurl` | Proxy for BitTorrent traffic (`http`, `socks4`, `socks5`, `socks5h`), for example `socks5h://user:password@example.com:2080` |
| `--proxymode` | `tracker` (HTTP trackers only, default), `peers` (peer connections only) or `full` (all traffic) |
| `--help`, `-h` | Show help and exit |
| `--version` | Show version and exit |

Example:

```bash
./TorrServer --port 8090 --path /opt/torrserver --logpath /opt/torrserver/server.log --httpauth
```

## Development

### Run locally

```bash
cd server
go run ./cmd
```

The web interface can be run separately with **yarn**, see [web/README.md](web/README.md):

```bash
cd web
yarn
NODE_OPTIONS=--openssl-legacy-provider yarn start
```

### Rebuild the web interface

After changing files in `web/`, rebuild the interface and include it in the server. Run this in the repository root:

```bash
NODE_OPTIONS=--openssl-legacy-provider go run gen_web.go --clean
```

### Build for other platforms

Set `GOOS` and `GOARCH` for the target. 32-bit Linux and Android builds (`arm`, `386`) also need the overlay from [`gen_go_overlay.go`](gen_go_overlay.go).

**Linux ARMv7**, from the repository root:

```bash
OVERLAY="$(go run gen_go_overlay.go)"
cd server
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -overlay="$OVERLAY" -tags=nosqlite -trimpath -ldflags="-s -w -checklinkname=0" -o ../dist/TorrServer-linux-arm7 ./cmd
```

**Android ARMv7**, with the Android NDK on Linux:

```bash
OVERLAY="$(go run gen_go_overlay.go)"
NDK_TOOLCHAIN="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64"
cd server
CC="$NDK_TOOLCHAIN/bin/armv7a-linux-androideabi21-clang" CGO_ENABLED=1 GOOS=android GOARCH=arm GOARM=7 go build -overlay="$OVERLAY" -tags=nosqlite -trimpath -ldflags="-s -w -checklinkname=0" -o ../dist/TorrServer-android-arm7 ./cmd
```

[`build-all.sh`](build-all.sh) builds every platform on Linux or macOS. Set `NDK_TOOLCHAIN` in it to your own NDK path first. Local builds are for testing, releases are built by GitHub.

### Make a release

Set the new version in [`version.go`](server/version/version.go), push it to `master`, then push a tag with the same name:

```bash
git tag MatriX.302-Tommix
git push origin MatriX.302-Tommix
```

GitHub then [builds every platform](.github/workflows/ts_release.yml), creates the release with the files, and publishes the [Docker image](.github/workflows/docker_image.yml). The tag becomes the version shown by the server. Keep its form, because the install scripts and client apps depend on it.

### Swagger

```bash
go install github.com/swaggo/swag/cmd/swag@latest
cd server
swag init -g web/server.go --parseDependency --parseInternal --parseDepth 5

# Format the annotations
swag fmt
```

Standard builds show only `/gst/settings` from the GStreamer API, `gst` builds show all `/gst/*` endpoints.

## API

The server has its own Swagger documentation at `/swagger/index.html`, for example <http://127.0.0.1:8090/swagger/index.html>.

## Authentication

Start the server with `--httpauth` (`-a`) and put a file named `accs.db` in the config directory (`--path`), next to `config.db`. It lists users and passwords in JSON:

```json
{
    "User1": "Pass1",
    "User2": "Pass2"
}
```

The server uses [HTTP Basic authentication](https://en.wikipedia.org/wiki/Basic_access_authentication), so use HTTPS when it is reachable from outside your network.

## Retrackers

When adding a torrent, TorrServer can change its trackers according to **Settings → Additional → Retrackers Mode**:

| Mode | Behavior |
| --- | --- |
| Don't add | Keep the torrent's own trackers |
| Add (default) | Add the configured list |
| Remove | Remove all trackers |
| Replace | Replace them with the configured list |

Related settings, in the same section or through `POST /settings`:

- **`TrackersListURL`**: address of a remote list, by default `trackers_best_ip.txt` from [ngosang/trackerslist](https://github.com/ngosang/trackerslist). Leave it empty to use this default list. If the download fails, `DefaultTrackers` is used.
- **`DefaultTrackers`**: your own trackers, one per line (`udp`, `http`, `https` or `wss`, `#` starts a comment). Used alone when the download fails, otherwise merged with the remote list.

Trackers from a file named `trackers.txt` in the config directory are always added. Only lines starting with `udp` or `http` are read from it.

## IP whitelist and blacklist

Put the lists in the config directory, next to `config.db`:

- `wip.txt`: whitelist. When it has entries, only these addresses can connect.
- `bip.txt`: blacklist. These addresses are blocked, also when they are in the whitelist.

Example:

```text
# a line starting with # is a comment
local:127.0.0.0-127.0.0.255
127.0.0.0-127.0.0.255
local:127.0.0.1
127.0.0.1
```

## Torznab

TorrServer can talk to **Torznab** indexers so you can search for torrents from tools like **Jackett** and **Prowlarr**, including searching several configured indexers at once.

Configure it in the web UI: **Settings → Torznab**.

### Indexer parameters

Each Torznab indexer needs:

- **Host URL**: full URL to the Torznab API endpoint.
  - Jackett example:

  ```text
  http://192.168.1.10:9117/api/v2.0/indexers/all/results/torznab/
  ```

  - Prowlarr example:

  ```text
  http://localhost:9696/1
  ```

  - Make sure to include the correct trailing slash (`/`) in your indexer's URL,
  as required by your Torznab provider. TorrServer will try to properly format the path,
  but matching your indexer's expected format is best to avoid connection issues.

- **API Key**: the key from your Torznab indexer manager.

### Enabling Torznab search

1. Open **Settings**.
2. Open the **Torznab** tab.
3. Turn on **Enable Torznab Search**.
4. Enter **Host URL** and **API Key**, then **Add Server** for each indexer.
5. **Save** settings.

## GStreamer

GStreamer adds HLS output for Matroska/WebM torrents and, when enabled, AVI files. Compatible video and AAC audio can be remuxed without quality loss; unsupported streams can be transcoded to H.264/AAC.

### The `-gst` binary

GStreamer support is available only in a binary compiled with the `gst` build tag. There is no runtime switch that can add `/gst/*` routes to a standard binary.

| Binary | GStreamer |
| --- | --- |
| `TorrServer-gst-<os>-<arch>` | Yes - `/gst/*` routes, remuxing, and transcoding |
| `TorrServer-<os>-<arch>` | No - `GET /gst/settings` reports `built_in: false` |

Use the `--gst` option of the install scripts, download a `TorrServer-gst-*` file from the [latest release](https://github.com/Tommixoft/TorrServer/releases/latest), or build it from the repository root:

```bash
cd server
CGO_ENABLED=0 go build -tags="nosqlite gst" -trimpath -ldflags="-s -w -checklinkname=0" -o ../dist/TorrServer-gst ./cmd
```

Supported gst targets are Windows amd64, Linux amd64/arm64, and macOS amd64/arm64. A Windows single-file build with an embedded runtime additionally uses the `embed_gstlib` tag and `server/gstreamer/gst-libs/win-x86_64`. [`build-gst-windows.ps1`](.github/scripts/build-gst-windows.ps1) builds it as `dist/TorrServer-gst-windows-amd64.exe`.

### Runtime loading

The gst build uses `purego` to load GStreamer at runtime. It is built with `CGO_ENABLED=0` and does not link GStreamer into the executable at build time.

| Runtime mode | Platforms | How it works |
| --- | --- | --- |
| System or custom path | Windows, Linux, macOS | Loads libraries and plugins from `GSTPath` or a platform installation |
| Portable `gst-lib/` beside the executable | Windows amd64 | Uses the normal GStreamer directory layout without embedding it |
| Embedded `gst-lib` | Windows amd64 | Extracts the runtime from the executable into a versioned TorrServer cache directory on first use |

Runtime roots are tried in this order:

1. `GSTPath` from settings.
2. Platform defaults such as `/usr`, `/usr/local`, the macOS framework/Homebrew prefixes, or the Windows MinGW install directory.
3. Windows only: `gst-lib/` beside the executable.
4. Windows only: the embedded runtime, when compiled with `embed_gstlib`.
5. The operating-system loader search path (`PATH`, `LD_LIBRARY_PATH`, or `DYLD_LIBRARY_PATH`).

Linux and macOS do not use a portable `gst-lib` directory. Install GStreamer system-wide or set `GSTPath`. When GStreamer loads successfully, its real version from `gst_version()` takes precedence over the configured fallback version.

### Runtime requirements

TorrServer requires **GStreamer 1.22 or newer** and `gst-discoverer-1.0`. The full package set is recommended because the pipeline may need HTTP/TLS support, container demuxers, codec parsers, audio decoders, `avenc_aac`, and `x264enc` depending on the source and configuration.

`HDRToSDR` additionally requires the custom `hdrtonemap` GStreamer element. It is included in the embedded Windows runtime. A system/custom runtime must provide a compatible plugin through its normal plugin directory or `GST_PLUGIN_PATH`.

### Installing GStreamer

Installation is required for Linux/macOS gst builds and Windows gst builds that do not embed or ship `gst-lib`.

**Debian / Ubuntu**

```bash
sudo apt-get update

sudo apt-get install -y --no-install-recommends \
  libgstreamer1.0-0 \
  libgstreamer-plugins-base1.0-0 \
  gstreamer1.0-plugins-base \
  gstreamer1.0-plugins-good \
  gstreamer1.0-plugins-bad \
  gstreamer1.0-plugins-base-apps \
  gstreamer1.0-plugins-ugly \
  gstreamer1.0-libav \
  gstreamer1.0-tools \
  ocl-icd-libopencl1 \
  ca-certificates
```

Package roles:

| Package group | Purpose |
| --- | --- |
| `libgstreamer1.0-0`, `libgstreamer-plugins-base1.0-0` | Core and GstApp libraries loaded by TorrServer |
| `gstreamer1.0-plugins-base`, `gstreamer1.0-plugins-base-apps` | Base elements and `gst-discoverer-1.0` |
| `gstreamer1.0-plugins-good` | HTTP source, Matroska/WebM demuxing, and common media elements |
| `gstreamer1.0-plugins-bad` | Modern codec parsers, timestamp helpers, and additional format support |
| `gstreamer1.0-plugins-ugly` | `x264enc` CPU fallback for H.264 transcoding |
| `gstreamer1.0-libav` | `avenc_aac` and FFmpeg-based codec support |
| `gstreamer1.0-tools` | `gst-inspect-1.0` diagnostics |
| `ocl-icd-libopencl1` | OpenCL loader for optional GPU HDR tone mapping; CPU fallback is used when unavailable |
| `ca-certificates` | TLS certificate validation for HTTPS sources |

The selected repository must provide GStreamer 1.22 or newer.

Hardware encoders are optional. They also require a compatible vendor driver and GStreamer encoder plugin; TorrServer tests the available candidates and falls back to `x264enc` when none can start.

**Fedora / RHEL / Rocky / AlmaLinux**

```bash
sudo dnf install -y \
  gstreamer1 \
  gstreamer1-plugins-base \
  gstreamer1-plugins-base-tools \
  gstreamer1-plugins-good \
  gstreamer1-plugins-bad-free \
  gstreamer1-plugins-ugly-free \
  gstreamer1-plugin-libav \
  ocl-icd \
  ca-certificates
```

`gstreamer1` provides `gst-inspect-1.0` and related tools; `gstreamer1-plugins-base-tools` provides `gst-discoverer-1.0`. On RHEL and derivatives, `gstreamer1-plugin-libav` may require [EPEL](https://docs.fedoraproject.org/en-US/epel/). Full `x264enc` support may require [RPM Fusion](https://rpmfusion.org/) or the equivalent repository for the distribution.

**Arch Linux**

```bash
sudo pacman -S --needed \
  gstreamer \
  gst-plugins-base \
  gst-plugins-good \
  gst-plugins-bad \
  gst-plugins-ugly \
  gst-libav \
  ocl-icd \
  ca-certificates
```

**macOS**

Install the [official GStreamer Runtime](https://gstreamer.freedesktop.org/download/#macos), or use the current Homebrew formula, which includes the GStreamer plugin sets:

```bash
brew install gstreamer
```

Set `GSTPath` when auto-detection cannot find the installation. Common roots are `/Library/Frameworks/GStreamer.framework/Versions/1.0`, `/opt/homebrew`, and `/usr/local`.

**Windows**

The embedded `TorrServer-gst-windows-amd64.exe` needs no separate GStreamer installation. For a dynamic build, install the **MinGW x86_64 Runtime** from [gstreamer.freedesktop.org](https://gstreamer.freedesktop.org/download/#windows). The runtime installer is sufficient; development files are not required to run TorrServer.

The default root is:

```text
C:\Program Files\gstreamer\1.0\mingw_x86_64
```

Alternatively, place the same runtime layout in `gst-lib/` beside the executable. Do not mix an MSVC installation path with the MinGW libraries or the bundled MinGW `hdrtonemap` plugin.

### Verifying the installation

Check the runtime and discoverer first:

```bash
gst-inspect-1.0 --version
gst-discoverer-1.0 --version
gst-inspect-1.0 souphttpsrc
gst-inspect-1.0 matroskademux
gst-inspect-1.0 mp4mux
gst-inspect-1.0 appsink
gst-inspect-1.0 avenc_aac
gst-inspect-1.0 x264enc
```

`avenc_aac` is needed when the selected audio is not already AAC. `x264enc` is the CPU fallback when video transcoding is enabled. Check `gst-inspect-1.0 hdrtonemap` only when `HDRToSDR` is required.

The shell commands require the GStreamer `bin` directory on `PATH`. For an embedded Windows build, use `GET /gst/echo` or the **GStreamer** settings tab instead. The health response reports `found`, `available`, and `works` for the native runtime, `gst-discoverer`, HDR tone mapping, and the embedded runtime where applicable.

### Web UI configuration

1. Open **Settings**.
2. Enable **PRO mode**.
3. Open the **GStreamer** tab.
4. Adjust options and click **Save GStreamer Settings**.

Settings are stored separately from the main BitTorrent settings and take effect for new tasks. Existing tasks keep the configuration with which they were created.

### `settings.json` block

GStreamer options are stored under the top-level `gstreamer` key in `settings.json`. Legacy keys `gst` and `GStreamer` are still read on load; saving from the web UI or API writes the `gstreamer` key.

Example (`settings.json`):

```json
{
  "gstreamer": {
    "GSTVersion": 1.22,
    "GSTPath": "",
    "Source": "stream",
    "MaxTasks": 0,
    "InactiveMinutes": 5,
    "AACBitrateKbps": 256,
    "AACChannels": 0,
    "AACSamplerate": 0,
    "SegmentSeconds": 6,
    "SegmentDiff": 20,
    "Subtitles": true,
    "TranscodeH264": false,
    "TranscodeH265": false,
    "TranscodeAV1": false,
    "TranscodeVP9": false,
    "TranscodeVP8": false,
    "TranscodeAVI": false,
    "HDRToSDR": false,
    "HardwareAcceleration": true,
    "UseGPU": true,
    "X264Ultrafast": false,
    "VideoBitrate": 10000
  }
}
```

On Windows, platform defaults use `GSTVersion: 1.28` and `GSTPath: "C:\\Program Files\\gstreamer\\1.0\\mingw_x86_64"`. Other platforms default to version `1.22` and an empty path.

| Field | Description |
| --- | --- |
| `GSTVersion` | Pipeline compatibility fallback, minimum `1.22`. A successfully detected runtime version takes precedence. |
| `GSTPath` | GStreamer installation root. Empty uses platform auto-detection. |
| `Source` | `stream` accepts any info hash; `play` requires a torrent already listed in TorrServer. |
| `MaxTasks` | Maximum concurrent GStreamer tasks. `0` is unlimited; the least recently active task is removed when the limit is exceeded. |
| `InactiveMinutes` | Freeze and release an idle pipeline after this timeout. The task is removed 20 minutes later if it stays inactive. |
| `AACBitrateKbps` | Bitrate for non-AAC audio transcoding. It is doubled for more than two channels. |
| `AACChannels` | Output channels for non-AAC audio. `0` uses the source value, clamped to 1-8; fallback is 2. |
| `AACSamplerate` | Output sample rate for non-AAC audio. `0` selects the nearest supported source rate; fallback is 48000 Hz. |
| `SegmentSeconds` | Target HLS duration. Copy mode uses Matroska Cue boundaries when available. |
| `SegmentDiff` | Keyframe alignment tolerance in copy mode. `0` disables the limit. |
| `Subtitles` | Expose supported embedded text subtitles as segmented WebVTT. Bitmap subtitles are not converted. |
| `TranscodeH264` | Convert H.264 video to H.264 instead of copying it. |
| `TranscodeH265` | Convert H.265/HEVC video to H.264 instead of copying it. |
| `TranscodeAV1` | Convert AV1 video to H.264 instead of copying it. |
| `TranscodeVP9` | Convert VP9 video to H.264 instead of copying it. |
| `TranscodeVP8` | Allow VP8 input and convert it to H.264. VP8 is rejected when disabled. |
| `TranscodeAVI` | Allow AVI input and convert its video to H.264. AVI is rejected when disabled. |
| `HDRToSDR` | Tone-map detected PQ/HLG HDR to SDR and convert the video to H.264. Requires `hdrtonemap`. |
| `HardwareAcceleration` | Use a tested hardware H.264 encoder when available; otherwise use `x264enc`. |
| `UseGPU` | Allow GPU video encoding and HDR processing. CPU fallbacks are used when unavailable. |
| `X264Ultrafast` | Use the x264 `ultrafast` preset instead of `veryfast`, reducing CPU load at the cost of compression efficiency. |
| `VideoBitrate` | Target H.264 video bitrate in kbps when video transcoding is active. |

With all `Transcode*` options disabled, H.264, H.265/HEVC, AV1, and VP9 video is copied. AAC audio is also copied; other audio codecs are decoded and encoded to AAC.

### API

**Settings** (requires authentication when `--httpauth` is enabled; read/write only in `-gst` builds):

- `GET /gst/settings` — on `-gst` builds: `built_in`, current config, and platform defaults; on standard builds: `{ "built_in": false }` only
- `POST /gst/settings` — update or reset config (`404` on standard builds)

  ```json
  { "action": "set", "config": { "GSTVersion": 1.22, "Source": "stream" } }
  ```

  Reset to defaults:

  ```json
  { "action": "def" }
  ```

**Streaming** (available in `-gst` builds):

| Endpoint | Description |
| --- | --- |
| `GET /gst/echo` | GStreamer / gst-discoverer health check |
| `GET /gst/:hash/probe` | Probe torrent file metadata (`index`, `id`, or `fileID` query); successful probes are cached for one hour |
| `GET /gst/:hash/master.m3u8` | Create/reuse a task and return the HLS master playlist (`index`, `audio`, and optional `seconds` query) |
| `GET /gst/:hash/video.m3u8` | HLS media playlist referenced by the master playlist |
| `GET /gst/:hash/init.mp4` | Initialization segment |
| `GET /gst/:hash/seg/*segment` | Media segment |
| `GET /gst/:hash/subs/:track.m3u8` | Segmented WebVTT subtitle playlist |
| `GET /gst/:hash/subs/:track/:segment.vtt` | WebVTT subtitle segment |
| `GET /gst/:hash/heartbeat` | Keep the task and its torrent active; returns torrent state details |
| `GET /gst/remove` | Dispose the task and drop the torrent cache (`hash` or `id` query) |

## License

[GPL-3.0](LICENSE). The torrent library in `server/third_party/torrent` is under [MPL-2.0](server/third_party/torrent/LICENSE).

## Credits

This fork is built on [TorrServer](https://github.com/YouROK/TorrServer) by [YouROK](https://github.com/YouROK). To support the original author, use [YooMoney](https://yoomoney.ru/to/410013733697114/200), [Boosty](https://boosty.to/yourok) or [TBank](https://www.tbank.ru/cf/742qEMhKhKn).

Thanks to everyone who tested and helped with the original project:

- [anacrolix](https://github.com/anacrolix) Matt Joiner
- [tsynik](https://github.com/tsynik) Nikk Gitanes
- [dancheskus](https://github.com/dancheskus) for react web GUI and PWA code
- [kolsys](https://github.com/kolsys) for initial Media Station X support
- [damiva](https://github.com/damiva) for Media Station X code updates
- [vladlenas](https://github.com/vladlenas) for NAS builds
- [pavelpikta](https://github.com/pavelpikta) Pavel Pikta for linux install script and more
- [Nemiroff](https://github.com/Nemiroff) Tw1cker
- [spawnlmg](https://github.com/spawnlmg) SpAwN_LMG for testing
- [TopperBG](https://github.com/TopperBG) Dimitar Maznekov for Bulgarian web translation
- [FaintGhost](https://github.com/FaintGhost) Zhang Yaowei for Simplified Chinese web translation
- [Anton111111](https://github.com/Anton111111) Anton Potekhin for sleep on Windows fixes
- [lieranderl](https://github.com/lieranderl) Evgeni for adding SSL support code
- [cocool97](https://github.com/cocool97) for openapi API documentation and torrent categories
- [shadeov](https://github.com/shadeov) for README improvements
- [butaford](https://github.com/butaford) Pavel for make docker file and scripts
- [filimonic](https://github.com/filimonic) Alexey D. Filimonov
- [leporel](https://github.com/leporel) Viacheslav Evseev
- and others
