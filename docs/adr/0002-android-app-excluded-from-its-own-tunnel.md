# The Android app is excluded from its own Tunnel

libp2p's sockets must stay outside the Tunnel or their packets loop back into it. We exclude the whole Skypier app from the Tunnel rather than protecting each socket, because one missed socket would break the Tunnel and the exclusion cannot miss any.

## Considered Options

- Protect each socket individually, using the TCP dialer and QUIC listener hooks in go-libp2p. This would send the user interface's own requests through the Tunnel, but is more fragile.

## Consequences

The user interface's own requests (IP lookup, blockchain RPC, IPFS) reveal the user's real IP address even while a Tunnel is up. For the same reason the interface cannot find the user's public IP by asking an outside service, so it shows the Node's IP while connected.
