# Imagem de desenvolvimento/execução do Organizador de Arquivos (Go).
# Inclui o necessário para COMPILAR (CGo/Fyne: gcc + headers GL/X11) e para
# EXECUTAR a interface gráfica (libs de runtime de GLFW/X11).
FROM golang:1.25-bookworm

ENV CGO_ENABLED=1 \
    GOFLAGS=-mod=mod \
    GOCACHE=/tmp/gocache \
    GOMODCACHE=/tmp/gomodcache \
    GOPATH=/tmp/gopath

RUN apt-get update && apt-get install -y --no-install-recommends \
        gcc pkg-config \
        curl ca-certificates file squashfs-tools desktop-file-utils xz-utils \
        xvfb xauth libgl1-mesa-dri \
        libgl1-mesa-dev xorg-dev libxkbcommon-dev libwayland-dev \
        libgl1 libglib2.0-0 libxkbcommon0 libxkbcommon-x11-0 libdbus-1-3 \
        libfontconfig1 libxcb-cursor0 libxcb-icccm4 libxcb-image0 \
        libxcb-keysyms1 libxcb-randr0 libxcb-render-util0 libxcb-shape0 \
        libxcb-xinerama0 libxcb-xkb1 fonts-noto-core \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /usr/local/bin/organizer ./cmd/organizer && \
    go build -trimpath -ldflags="-s -w" -o /usr/local/bin/organizer-gui ./cmd/organizer-gui

CMD ["organizer", "--help"]
