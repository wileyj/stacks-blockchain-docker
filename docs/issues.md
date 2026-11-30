# Common issues

`sbd doctor` checks the usual causes first: the Compose version, Docker, `.env`, disk space, memory, and
services left running.

## Postgres: "No space left on device"

```
pq: could not resize shared memory segment "/PostgreSQL.2058389254" to 12615680 bytes: No space left on device
```

Despite the message, this is about memory, not disk. Raise `PG_SHMSIZE` in `.env` (default `256MB`).

## Port already in use

Something else on the host is using the port. Find it (e.g. `ss -ltnp | grep 3999`), then stop it or
change the port in `.env`.

## HTTPS works from outside, but not from your own network

Your domain points at your public IP, and many routers don't route traffic from inside back to it. Test
from outside (a phone off Wi-Fi). For use at home, point the name at the host's local address in your
local DNS, or turn on "NAT loopback" on the router.

## Containers won't start

Docker sometimes gets stuck. Restart it and try again: `sudo systemctl restart docker`.

## The API and the node are out of step

If the node stops syncing and the API logs something like
`DB does not contain a parent block at height 1970`, the API's database no longer matches the chain. Start
both again from the same snapshot:

```bash
docker compose --profile '*' down
docker compose run --rm seed
docker compose up -d
# sbd: sbd stop && sbd seed && sbd start
```

To sync from scratch instead, run `docker compose run --rm reset` (or `sbd reset`) before starting.

## "function bit_xor(integer) does not exist"

The API's database is PostgreSQL 13, which the API no longer supports, and it's too old to upgrade in
place. Start again from a snapshot, as above.

## BNS data

Only needed when syncing from scratch: uncomment `BNS_IMPORT_DIR` in `.env` and run
`docker compose run --rm bns` (or `sbd bns`) first. A snapshot already includes it.
