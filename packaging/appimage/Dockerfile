# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# Entorno para construir el AppImage: Debian 13 (Qt 6.8, glibc 2.41). Lo compilado aquí funciona con ese Qt o uno más
# nuevo y en sistemas con glibc 2.41 o posterior (Debian 13, Void, Arch, Fedora 42, Ubuntu 25.04…). Ver construir.sh.
FROM debian:trixie

RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates curl git build-essential pkgconf file patchelf squashfs-tools \
        qt6-base-dev qt6-declarative-dev qt6-svg-plugins qt6-wayland qt6-image-formats-plugins qt6-qpa-plugins \
        qml6-module-qtquick qml6-module-qtquick-controls qml6-module-qtquick-templates qml6-module-qtquick-layouts \
        qml6-module-qtquick-window qml6-module-qtquick-dialogs qml6-module-qtquick-effects qml6-module-qtqml \
        qml6-module-qtqml-models qml6-module-qtqml-workerscript qml6-module-qtcore \
        qml6-module-org-kde-layershell layer-shell-qt \
    && rm -rf /var/lib/apt/lists/*

# Go de go.dev (el de Debian es más antiguo que el que pide go.mod).
ARG GO_VERSION=1.27.4
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -C /usr/local -xz
ENV PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local GOFLAGS=-modcacherw
