ARG DEVCONTAINER_VERSION=debian
ARG GOLANG_VERSION=1.24
ARG DOCKERFMT_VERSION=latest
ARG SHFMT_VERSION=latest

# ##############################
# builder images
# ##############################

# golang
# https://hub.docker.com/_/golang
FROM golang:${GOLANG_VERSION} AS golang-builder

# dockerfmt
# https://github.com/reteps/dockerfmt
ARG DOCKERFMT_VERSION
RUN go install github.com/reteps/dockerfmt@${DOCKERFMT_VERSION}

# shfmt
# https://github.com/mvdan/sh
ARG SHFMT_VERSION
RUN go install mvdan.cc/sh/v3/cmd/shfmt@${SHFMT_VERSION}

# helmfile
# https://github.com/helmfile/helmfile
# https://github.com/helmfile/helmfile/pkgs/container/helmfile
FROM ghcr.io/helmfile/helmfile:latest AS helmfile-builder

# ##############################
# main image
# ##############################
# https://hub.docker.com/r/microsoft/devcontainers-base
FROM mcr.microsoft.com/devcontainers/base:${DEVCONTAINER_VERSION}

RUN apt-get -y update
RUN apt-get -y install \
    ca-certificates \
    curl \
    bash \
    git \
    nano \
    unzip \
    gnupg

# awscli v2
RUN curl "https://awscli.amazonaws.com/awscli-exe-linux-$(uname -m).zip" -o /awscliv2.zip \
    && unzip /awscliv2.zip \
    && rm /awscliv2.zip \
    && ./aws/install

# docker
RUN install -m 0755 -d /etc/apt/keyrings
RUN curl -fsSL https://download.docker.com/linux/debian/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg
RUN chmod a+r /etc/apt/keyrings/docker.gpg
RUN echo \
    "deb [arch="$(dpkg --print-architecture)" signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/debian \
    "$(. /etc/os-release && echo "$VERSION_CODENAME")" stable" \
    | tee /etc/apt/sources.list.d/docker.list >/dev/null
RUN apt-get -y update
RUN apt-get -y install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# dockerfmt
# refs above
COPY --from=golang-builder /go/bin/dockerfmt /usr/local/bin/

# shfmt
# refs above
COPY --from=golang-builder /go/bin/shfmt /usr/local/bin/

# kubectl
# https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/#install-kubectl-binary-with-curl-on-linux
RUN curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/$(uname -m | sed 's/aarch64/arm64/' | sed 's/x86_64/amd64/')/kubectl"
RUN mv kubectl /usr/local/bin/kubectl
RUN chmod +x /usr/local/bin/kubectl

# helm
# https://github.com/helm/helm
# https://helm.sh/docs/intro/install/#from-script
RUN curl -fsSL -o /get_helm.sh https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 \
    && chmod 700 /get_helm.sh \
    && /get_helm.sh \
    && rm /get_helm.sh

# helm-diff
RUN helm plugin install https://github.com/databus23/helm-diff

# helm-git
RUN helm plugin install https://github.com/aslafy-z/helm-git

# helmfile
# refs above
COPY --from=helmfile-builder /usr/local/bin/helmfile /usr/local/bin/helmfile