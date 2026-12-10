# Docker

You need Docker with **Compose 2.24.0 or newer** (2.27.2 or newer is best). Check with:

```bash
docker compose version
```

If it's missing or older, install it:

- **Mac or Windows:** [Docker Desktop](https://docs.docker.com/desktop/), which includes Compose.
- **Linux:** [Docker Engine](https://docs.docker.com/engine/install/) with the Compose plugin. On
  Debian-based systems that's `sudo apt-get install docker-compose-plugin` once Docker's repository is
  set up (below).

## Debian and Ubuntu install

This installs Docker, the Compose plugin and git. It picks Docker's repository for your system
(`debian` or `ubuntu`) from `/etc/os-release`. On a derivative such as Linux Mint, replace
`$ID` with `ubuntu` or `debian`, whichever it's based on. For other systems, see
[Docker's instructions](https://docs.docker.com/engine/install/).

```bash
sudo apt-get update && sudo apt-get install -y ca-certificates curl gnupg git
sudo install -m 0755 -d /etc/apt/keyrings
. /etc/os-release
curl -fsSL "https://download.docker.com/linux/$ID/gpg" | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/$ID $VERSION_CODENAME stable" \
  | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
sudo apt-get update && sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
sudo usermod -aG docker $USER     # then log out and back in
```

## Running without sudo

Adding yourself to the `docker` group (the last line above) lets you run `docker compose` and `sbd`
without `sudo`. Be aware that this group is as powerful as root on that machine
([details](https://docs.docker.com/engine/install/linux-postinstall/#manage-docker-as-a-non-root-user)).

Deleting, seeding and upgrading data all run in containers, so they don't need `sudo` either.
