# Configuration

Settings are in `.env`, which starts as a copy of [`sample.env`](../sample.env). `sample.env` also
explains each setting.

## Node and signer settings

`conf/<network>/Config.toml` (the node) and `Signer.toml` (the signer) are **generated** on every start
from `.env` and the templates in `conf/<network>/`. Don't edit them: the next start overwrites them.
Put your own settings in:

- `conf/<network>/Config.overrides.toml` for the node: any `stacks-node` setting. Yours win over the
  generated ones.
- `conf/<network>/Signer.overrides.toml` for the signer.

The node checks the result before it starts, and stops with a message if it rejects a setting.

The node sends each block to the API (and to the signer, if running), and waits until it's taken. So
if the API is down, the node pauses until it's back.

An older hand-edited `Config.toml` is kept as `Config.toml.legacy`; `sbd migrate` moves your settings
from it into `Config.overrides.toml` ([Upgrading](./upgrade.md#an-install-from-before-the-compose-layout)).

The templates come from stacks-core's own samples (`conf/upstream/`). Update them with
`tools/sync-upstream-conf.sh`.

## Settings you may want to change

| Setting | What it does | Default |
|---|---|---|
| `NETWORK` | `mainnet` or `testnet` | `mainnet` |
| `COMPOSE_PROFILES` | The services to run: `node,api`, plus any of `signer`, `proxy`, `monitoring` | `node,api` |
| `DATA_ROOT` | Where the data goes | `./persistent-data` |
| `STACKS_DATA_DIR`, `POSTGRES_DATA_DIR`, `SIGNER_DATA_DIR` | One component's data elsewhere, e.g. on its own disk | under `DATA_ROOT` |
| `BTC_HOST`, `BTC_P2P_PORT` | The Bitcoin node to follow. Use your own if you can | `bitcoin.mainnet.stacks.org`, `8333` |
| `TBTC_HOST`, `TBTC_P2P_PORT` | The same on testnet | `bitcoin.regtest.hiro.so`, `18444` |
| `STACKS_P2P_ADDRESS` | The address other nodes can reach yours on (`host:port`). Leave it empty behind NAT ([details](./requirements.md#behind-a-nat)) | empty |
| `SIGNER_PRIVATE_KEY`, `TESTNET_SIGNER_PRIVATE_KEY` | The signer's key, if you run one | empty |
| `API_BIND_ADDR`, `RPC_BIND_ADDR` | Where the API (3999) and node RPC (20443) listen. `0.0.0.0` opens them to other machines | `127.0.0.1` |
| `PROXY_HTTP_PORT`, `PROXY_HTTPS_PORT`, `PROXY_BIND_ADDR` | The proxy's ports and address | `80`, `443`, `0.0.0.0` |
| `PROXY_TLS`, `PROXY_DOMAIN`, `PROXY_ACME_EMAIL` | HTTPS for the proxy; with a domain, a Let's Encrypt certificate ([details](./usage.md#exposing-services)) | off |
| `PG_USER`, `PG_PASSWORD` | The database user and password. Set them before the first start or seed: after that, changing them here doesn't change the database | `postgres`, `postgres` |
| `POSTGRES_LOCAL`, `POSTGRES_LOCAL_PORT` | `1` lets tools on this host reach the database | `0`, `5432` |
| `GRAFANA_ADMIN_PASSWORD` and other monitoring settings | See [Monitoring](./monitoring.md) | |
| `SBD_UI_REFERENCE_API` | `sbd ui`: compare with a public node's height, e.g. `https://api.hiro.so` | empty |
| `SBD_UI_CHECK_RELEASES` | `sbd ui`: `1` checks hourly for newer stacks-core, signer and API releases | empty |
| `SEED_DEFER_INDEXES`, `SEED_DOWNLOAD_DIR`, `SEED_CONNECTIONS` | The snapshot download ([details](./usage.md#start-from-a-snapshot)). `sbd init` sets `SEED_DEFER_INDEXES` on mainnet | |
| `STACKS_BLOCKCHAIN_VERSION`, `STACKS_SIGNER_VERSION`, `STACKS_BLOCKCHAIN_API_VERSION` | Image versions, tested together. `sbd update --all` moves them to the tested set ([Upgrading](./upgrade.md)) | the tested set |
| `POSTGRES_VERSION` | The postgres major. Raising it needs a database upgrade ([details](./usage.md#upgrade-postgres-to-a-new-major)) | `17` |
| `STACKS_LOG_DEBUG`, `STACKS_LOG_JSON` | More detailed, or JSON, node logs | `0` |
| `STACKS_SHUTDOWN_TIMEOUT` | Seconds the node gets to stop cleanly. Keep the default | `1200` |
| `API_OBSERVER_TIMEOUT_MS` | How long the node waits for the API to take a block. Keep it at 60 s or more | `60000` |
| `STACKS_API_ENABLE_FT_METADATA`, `STACKS_API_ENABLE_NFT_METADATA` | Store token metadata in the API (commented out) | off |
| `BNS_IMPORT_DIR` | Import legacy BNS data when syncing from scratch (commented out) | `/bns-data` |

Leave the rest as they are. They connect the services to each other: `DOCKER_NETWORK`, `AUTH_TOKEN`,
`STACKS_SIGNER_PORT`, the other `PG_*` settings, the `STACKS_CORE_*` and `STACKS_BLOCKCHAIN_API_*` ports and
hosts, `NODE_ENV`, `GIT_TAG`, `RUST_BACKTRACE` and the metrics ports. `sbd init` asks for `PG_USER`,
and generates `AUTH_TOKEN`, `PG_PASSWORD` and, with monitoring, `GRAFANA_ADMIN_PASSWORD` for you.
