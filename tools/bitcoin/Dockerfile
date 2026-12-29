# Bitcoin Core from its release files, verified in the build: at least MIN_SIGS builder signatures over
# SHA256SUMS (keys from bitcoin-core/guix.sigs), then the archive's checksum. Prototype for issue #13:
# the optional bitcoin profile; not used by compose.yaml yet.
FROM debian:trixie-slim AS fetch
ARG BITCOIN_VERSION=32.1
ARG MIN_SIGS=3
ARG TARGETARCH
# A failure anywhere in a pipe (gpg | grep, grep | sha256sum) fails the step
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
RUN apt-get update -qq && apt-get install -qq -y --no-install-recommends ca-certificates curl gnupg git >/dev/null
WORKDIR /fetch
RUN set -eu; \
    case "${TARGETARCH:-amd64}" in amd64) arch=x86_64-linux-gnu ;; arm64) arch=aarch64-linux-gnu ;; *) echo "unsupported ${TARGETARCH}" >&2; exit 1 ;; esac; \
    base="https://bitcoincore.org/bin/bitcoin-core-${BITCOIN_VERSION}"; \
    curl -fsSLO "${base}/SHA256SUMS" && curl -fsSLO "${base}/SHA256SUMS.asc" && curl -fsSLO "${base}/bitcoin-${BITCOIN_VERSION}-${arch}.tar.gz"; \
    git clone -q --depth 1 https://github.com/bitcoin-core/guix.sigs /guix.sigs; \
    gpg -q --import /guix.sigs/builder-keys/*.gpg 2>/dev/null || true; \
    good="$(gpg --status-fd 1 --verify SHA256SUMS.asc SHA256SUMS 2>/dev/null | grep -c '^\[GNUPG:\] GOODSIG' || true)"; \
    echo "good builder signatures: ${good}"; \
    [ "${good}" -ge "${MIN_SIGS}" ] || { echo "only ${good} good signatures (want ${MIN_SIGS})" >&2; exit 1; }; \
    grep " bitcoin-${BITCOIN_VERSION}-${arch}.tar.gz\$" SHA256SUMS | sha256sum -c -; \
    tar -xzf "bitcoin-${BITCOIN_VERSION}-${arch}.tar.gz" --strip-components=1 -C /fetch "bitcoin-${BITCOIN_VERSION}/bin/bitcoind" "bitcoin-${BITCOIN_VERSION}/bin/bitcoin-cli"

FROM debian:trixie-slim
RUN useradd -r -m -u 10001 bitcoin && mkdir -p /data && chown bitcoin:bitcoin /data
COPY --from=fetch /fetch/bin/bitcoind /fetch/bin/bitcoin-cli /usr/local/bin/
USER 10001
VOLUME /data
ENTRYPOINT ["bitcoind", "-datadir=/data", "-printtoconsole"]
