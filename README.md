# flux

Zero-dependency LAN file transfer tool written in Go.

## Build

```sh
go build -o flux main.go
```

## Usage

### 1\. Receive

Starts an HTTP server on port `:8080` and prints available local IPs.

```sh
./flux recv
```

  * **Destination:** `~/flux/` (created automatically)

### 2\. Send

Uploads a file to the receiver.

```sh
./flux send <receiver_ip>:8080 <path/to/file>
```

**Example:**

```sh
./flux send 192.168.1.15:8080 ./documents/report.pdf
```

## Troubleshooting

  * **Network Unreachable:** Ensure both devices are on the **same WiFi**.
  * **Firewall:** Allow port `8080` if transfers hang or fail immediately.
