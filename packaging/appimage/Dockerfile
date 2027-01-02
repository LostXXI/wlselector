# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# Entorno para construir el AppImage: Ubuntu 20.04 (glibc 2.31) con el Qt 6.8 oficial (que pide glibc 2.28). Lo
# compilado aquí funciona en sistemas con esa glibc o una más nueva: Ubuntu 20.04, Mint 20, Debian 11, Slackware 15.0,
# RHEL/Alma/Rocky 9, openSUSE Leap 15 y todas las posteriores (Fedora, Arch, Void…). Ver construir.sh.
# herramientas.sh compila lo que el AppImage lleva además de WLSelector (y lo que Ubuntu 20.04 tiene demasiado antiguo).
FROM ubuntu:20.04

ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates curl git build-essential pkgconf file patchelf squashfs-tools zstd xz-utils \
        python3.9 python3.9-venv ninja-build nasm libexpat1-dev libffi-dev libxml2-dev autoconf automake libtool \
        xutils-dev gperf \
        libxkbcommon-dev libxkbcommon-x11-dev libgl-dev libegl-dev libegl1-mesa-dev \
        libgles-dev libfontconfig1-dev libfreetype-dev libdbus-1-dev libglib2.0-dev \
        libxcb-icccm4 libxcb-image0 libxcb-keysyms1 libxcb-render-util0 libxcb-xkb1 libxcb-randr0 \
        libxcb-shape0 libxcb-xinerama0 libxcb-xfixes0 libxcb-sync1 libxcb-shm0 libx11-xcb1 \
        libxcb1-dev libxcb-render0-dev libxcb-render-util0-dev libxcb-image0-dev libxcb-shm0-dev \
        libx264-dev libva-dev libdrm-dev zlib1g-dev libass-dev libsndfile1-dev \
        libxss-dev libxpresent-dev libxrandr-dev libxinerama-dev libx11-dev libxext-dev libxrender-dev \
        libcairo2-dev libgdk-pixbuf2.0-dev liblz4-dev \
        xdotool x11-utils x11-xserver-utils wmctrl \
    && rm -rf /var/lib/apt/lists/*

# meson y cmake nuevos (los de Ubuntu son antiguos; meson 1.11 es la última para Python 3.9), jinja2 (libplacebo) y aqtinstall (descarga el Qt oficial de
# download.qt.io).
RUN python3.9 -m venv /opt/py && /opt/py/bin/pip install --no-cache-dir aqtinstall==3.3.0 meson==1.11.2 jinja2==3.1.6 \
        cmake==3.31.6
ENV PATH=/opt/py/bin:$PATH
RUN /opt/py/bin/aqt install-qt linux desktop 6.8.3 linux_gcc_64 -m qtimageformats -O /opt/qt \
    && rm -rf /opt/qt/6.8.3/gcc_64/doc /opt/qt/6.8.3/gcc_64/examples aqtinstall.log

# Go de go.dev (el de Ubuntu es más antiguo que el que pide go.mod) y Rust (para awww).
ARG GO_VERSION=1.27.4
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -C /usr/local -xz
ARG RUST_VERSION=1.101.0
ENV RUSTUP_HOME=/opt/rustup CARGO_HOME=/opt/rust
RUN curl -fsSL https://sh.rustup.rs | sh -s -- -y -q --profile minimal --default-toolchain "$RUST_VERSION" --no-modify-path

# Cabeceras del núcleo de Ubuntu 22.04 (Linux 5.15), en /opt/kh, solo para lswt (usa Landlock, de Linux 5.13; las de
# Ubuntu 20.04 son de la 5.4). apt comprueba la firma; no se instalan en el sistema.
RUN echo "deb http://archive.ubuntu.com/ubuntu jammy-updates main" > /etc/apt/sources.list.d/jammy.list \
    && apt-get update -qq && cd /tmp && apt-get download -qq linux-libc-dev/jammy-updates \
    && dpkg -x linux-libc-dev_*.deb /opt/kh && rm -f linux-libc-dev_*.deb /etc/apt/sources.list.d/jammy.list \
    && rm -rf /var/lib/apt/lists/* && test -f /opt/kh/usr/include/linux/landlock.h

# Para compilar libva con X11 (DRI3: la de Ubuntu 20.04 solo sabe DRI2, que Xwayland no tiene) y libdisplay-info
# (su lista de fabricantes de pantallas, pnp.ids, viene en hwdata).
RUN apt-get update -qq && apt-get install -y --no-install-recommends libx11-xcb-dev libxcb-dri3-dev hwdata \
    && rm -rf /var/lib/apt/lists/*

COPY herramientas.sh /opt/herramientas.sh
RUN sh /opt/herramientas.sh

ENV PATH=/usr/local/go/bin:/opt/qt/6.8.3/gcc_64/bin:$PATH GOTOOLCHAIN=local GOFLAGS=-modcacherw \
    PKG_CONFIG_PATH=/opt/qt/6.8.3/gcc_64/lib/pkgconfig QT=/opt/qt/6.8.3/gcc_64
