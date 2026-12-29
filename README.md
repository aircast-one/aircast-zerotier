# aircast-zerotier

The ZeroTier extension: puts a drone on your ZeroTier network, next to the cameras and computers already on it.

![The extension's page: the drone's node ID and the field to join a network](docs/page.png)

[Aircast](https://aircast.one/?utm_source=github&utm_medium=readme&utm_campaign=aircast-zerotier) sends live drone video and telemetry over 4G or Starlink from a Raspberry Pi. The software is free: flash one SD card and fly.

**[Get the free setup guide →](https://aircast.one/docs/start/what-you-need?utm_source=github&utm_medium=readme&utm_campaign=aircast-zerotier)**

The extension reaches drones through the Aircast store. The zip carries ZeroTier's own `zerotier-one` program, because Debian does not have it. The extension starts that program, keeps its identity and networks in `/var/lib/aircast-zerotier/zerotier-one`, and talks to it on `127.0.0.1:9993`. If the program stops, the extension stops too and systemd starts both again.

It serves its API on `/run/aircast-zerotier/api.sock`, and aircastd forwards `/api/v1/extensions/@aircast/zerotier/…` to it:

| Call | What it does |
| --- | --- |
| `GET /status` | node ID, and for every joined network its ID, name, state, addresses and interface |
| `POST /networks` | `{"network": "<16-character ID>"}`; join it |
| `DELETE /networks?network=<ID>` | leave it |
| `GET /page` | its settings page |
| `GET /openapi.json` | the document aircastd adds to its own |

A network's `status` is ZeroTier's own word: `OK`, `REQUESTING_CONFIGURATION`, `ACCESS_DENIED` (a private network that has not approved this node yet), `NOT_FOUND`.

## What it does not do yet

- It needs the permission `full`, because ZeroTier makes network interfaces.
- It does not take the `remote-access` role, so aircastd does not show a ZeroTier address as the drone's remote address. aircastd follows one remote access extension.
- It declares no `tunnel`, because a ZeroTier interface is named after its network. In No-trace mode aircastd does not open that interface, and a backup does not carry the node's identity.
- A fight-mode card keeps nothing, so the drone gets a new node ID on every start and has to be approved again.
- A drone that already runs its own `zerotier-one` service has port 9993 taken, and the extension keeps restarting.

## Development

```sh
just test      # unit tests and lint
just package   # build dist/zerotier.zip
```

`package.sh` downloads the `zerotier-one` packages pinned in it, checks their sha256 and takes the programs out of them. The zip has the 64-bit programs in `arm64/` and the 32-bit ones in `armhf/`, and a drone gets only its own.

To try it on one drone, send `dist/zerotier.zip` on its **Extensions** page under **Add your own**.

## Release

1. Raise `version` in `extension.json` and merge it.
2. Tag that commit `v` and the version, like `v0.1.0`. The release then has `zerotier.zip`.
3. Send the repository's link to the Aircast store. Drones get it after the review.
