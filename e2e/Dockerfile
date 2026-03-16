# CyberD E2E Test Environment
# Simulates OpenWrt/ARM Linux environment

FROM debian:bullseye-slim

# Install required packages
RUN apt-get update && apt-get install -y \
    socat \
    curl \
    jq \
    procps \
    systemd \
    systemd-sysv \
    netcat \
    expect \
    psmisc \
    && rm -rf /var/lib/apt/lists/*

# Create mock serial devices directory
RUN mkdir -p /dev /tmp/cyberd /usrdata/cyberd

# Create fake serial ports using socat
# ttyOUT and ttyOUT2 will be linked to TCP ports for testing
EXPOSE 8080 12345 12346

# Copy test binary and scripts
COPY build/cyberd-armhf /usrdata/cyberd/cyberd
COPY e2e/scripts/ /usrdata/cyberd/tests/
COPY e2e/fixtures/ /usrdata/cyberd/fixtures/

# Make binary executable
RUN chmod +x /usrdata/cyberd/cyberd /usrdata/cyberd/tests/*.sh

# Create symlinks for serial ports (will be created at runtime by entrypoint)
RUN ln -sf /usrdata/cyberd/cyberd /usr/bin/cyberd

WORKDIR /usrdata/cyberd

# Entrypoint script
COPY e2e/docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["test"]
