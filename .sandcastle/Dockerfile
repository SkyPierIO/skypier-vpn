FROM golang:1.27-bookworm AS go

FROM node:26-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends git curl jq build-essential \
  && rm -rf /var/lib/apt/lists/*

COPY --from=go /usr/local/go /usr/local/go

ARG AGENT_UID=1000
ARG AGENT_GID=1000
RUN groupmod -o -g $AGENT_GID node && usermod -o -u $AGENT_UID -g $AGENT_GID -d /home/agent -m -l agent node
USER ${AGENT_UID}:${AGENT_GID}

ENV PATH="/home/agent/.local/bin:/home/agent/go/bin:/usr/local/go/bin:$PATH"

# Same staticcheck version as CI.
RUN go install honnef.co/go/tools/cmd/staticcheck@v0.7.0
RUN curl -fsSL https://claude.ai/install.sh | bash

WORKDIR /home/agent
ENTRYPOINT ["sleep", "infinity"]
