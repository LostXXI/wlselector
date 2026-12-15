#!/bin/sh
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# packaging/appimage/construir.sh — construye dist/WLSelector-<versión>-x86_64.AppImage.
#
# Compila dentro de un contenedor de Debian 13 (Docker o Podman), sea cual sea tu sistema: el AppImage lleva el Qt 6.8 y
# la glibc 2.41 de Debian 13, así que funciona en esa Debian y en lo más nuevo (Void, Arch, Fedora 42, Ubuntu 25.04…).
# La primera vez descarga la imagen de Debian con Qt (~1 GB) y el runtime oficial de AppImage (comprobando su suma).

set -eu
DIR=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$DIR"

RUNTIME_VERSION=20251108
RUNTIME_SHA256=2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d
IMAGEN=wlselector-appimage

V='\033[1;32m'; A='\033[1;33m'; R='\033[1;31m'; N='\033[0m'
[ -t 1 ] || { V=''; A=''; R=''; N=''; }
paso()  { printf '%b==>%b %s\n' "$V" "$N" "$*"; }
error() { printf '%berror:%b %s\n' "$R" "$N" "$*" >&2; exit 1; }

case "${1:-}" in -h|--help) sed -n '4,8p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;; esac

# Docker o Podman (con Podman sin root, --userns=keep-id hace que los archivos sean tuyos).
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    C=docker; COMO_YO="--user $(id -u):$(id -g)"
elif command -v podman >/dev/null 2>&1; then
    C=podman; COMO_YO="--userns=keep-id"
elif command -v docker >/dev/null 2>&1; then
    error "Docker no responde: ¿está en marcha el servicio y tu usuario en el grupo «docker»? (después de añadirlo, cierra sesión)"
else
    error "hace falta Docker o Podman."
fi
[ -z "$(git status --porcelain 2>/dev/null)" ] || printf '%baviso:%b hay cambios sin commit: la versión lo dirá («+commit.modificado»).\n' "$A" "$N"

# La red del equipo (--network host): sirve también con núcleos sin las piezas de red de los contenedores.
paso "Preparando el entorno de Debian 13 ($C)…"
DOCKER_BUILDKIT=0 $C build --network host -q -t "$IMAGEN" packaging/appimage >/dev/null

mkdir -p build/appimage
RT=build/appimage/runtime-x86_64
if ! echo "$RUNTIME_SHA256  $RT" | sha256sum -c --quiet - >/dev/null 2>&1; then
    paso "Descargando el runtime de AppImage $RUNTIME_VERSION…"
    curl -fsSL -o "$RT.tmp" "https://github.com/AppImage/type2-runtime/releases/download/$RUNTIME_VERSION/runtime-x86_64"
    echo "$RUNTIME_SHA256  $RT.tmp" | sha256sum -c --quiet - >/dev/null 2>&1 || { rm -f "$RT.tmp"; error "el runtime descargado no es el esperado (suma distinta)."; }
    mv "$RT.tmp" "$RT"
fi

# shellcheck disable=SC2086
$C run --rm --network host $COMO_YO -e HOME=/tmp -v "$DIR:/src" -w /src "$IMAGEN" sh packaging/appimage/dentro.sh
