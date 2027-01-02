#!/bin/sh
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# packaging/appimage/herramientas.sh — lo ejecuta el Dockerfile (como root, dentro de Ubuntu 20.04): compila lo que el
# AppImage lleva además de WLSelector, con versiones y commits fijos:
#
#   - layer-shell-qt (LGPL) contra el Qt 6.8 oficial, en el Qt de /opt/qt;
#   - ffmpeg, libplacebo y mpv (con libmpv) en /opt/fx;
#   - mpvpaper, lswt, wlr-randr, swaybg, xwinwrap y awww en /opt/herr/bin.
#
# Son programas aparte de WLSelector: no se enlazan con él ni se cambian. Sus licencias quedan en /opt/herr/licencias y
# su código, tal cual se compiló, en /opt/herr/fuentes (el AppImage las lleva y el código se publica junto a él).

set -eu
export PATH=/opt/py/bin:$PATH
Q=/opt/qt/6.8.3/gcc_64
FX=/opt/fx
H=/opt/herr
W=/tmp/herramientas
mkdir -p "$W" "$H/bin" "$H/licencias" "$H/fuentes"
cd "$W"

# traer <nombre> <url> <etiqueta> <commit>: clona la etiqueta y comprueba que es el commit esperado.
traer() {
    # (hasta tres intentos: a veces un servidor responde con un error pasajero, p. ej. 502)
    for intento in 1 2 3; do
        rm -rf "$1"
        git -c advice.detachedHead=false clone -q --depth 1 --recursive -b "$3" "$2" "$1" && break
        [ "$intento" = 3 ] && { echo "error: no se pudo descargar $1 de $2" >&2; exit 1; }
        sleep 20
    done
    c=$(git -C "$1" rev-parse HEAD)
    [ "$c" = "$4" ] || { echo "error: $1 $3 es el commit $c, no el esperado $4" >&2; exit 1; }
    # El código tal cual, con sus submódulos, para publicarlo junto al AppImage.
    tar -C "$W" --exclude=.git -czf "$H/fuentes/$1-$3.tar.gz" "$1"
}
licencia() { # licencia <nombre> <archivos…>
    n=$1; shift
    for f in "$@"; do cp "$W/$n/$f" "$H/licencias/$n-$(basename "$f").txt"; done
}
nucleos=$(nproc)

# ── Wayland 1.23 y sus protocolos (los de Ubuntu 20.04 son antiguos). Solo para compilar: al usarlo, la biblioteca
# de Wayland es la del sistema (lo que se compila aquí pide la 1.20 o más nueva, como con Ubuntu 22.04). ───────────
traer wayland https://gitlab.freedesktop.org/wayland/wayland.git 1.23.1 a9fec8dd65977c57f4039ced34327204d9b9d779
meson setup wayland/b wayland --prefix=/usr/local --libdir=lib -Dtests=false -Ddocumentation=false -Ddtd_validation=false \
    >/dev/null
ninja -C wayland/b install >/dev/null
export PKG_CONFIG_PATH=/usr/local/lib/pkgconfig:/usr/local/share/pkgconfig
traer wayland-protocols https://gitlab.freedesktop.org/wayland/wayland-protocols.git 1.45 0091197f5c1b1f2c131f1410e99f9c95d50646be
meson setup wayland-protocols/b wayland-protocols -Dtests=false --prefix=/usr/local >/dev/null
ninja -C wayland-protocols/b install >/dev/null
mkdir -p "$W/pc"
cp /usr/local/lib/pkgconfig/wayland-client.pc "$W/pc/"
# xcb-util-cursor (la ventana de Qt en X11 la necesita y Ubuntu 20.04 no la tiene): va en el AppImage.
traer xcb-util-cursor https://gitlab.freedesktop.org/xorg/lib/libxcb-cursor.git xcb-util-cursor-0.1.6 \
    7b0fa99aa13084a9bf7be4180066f6a74b0adef1
(cd xcb-util-cursor && ./autogen.sh --prefix=/usr/local --libdir=/usr/local/lib --disable-static >/dev/null \
    && make -j"$nucleos" >/dev/null && make install >/dev/null)
licencia xcb-util-cursor COPYING
ldconfig

# ── layer-shell-qt (para la ventana en Wayland), en el Qt oficial ───────────────────────────────────────────────────
traer extra-cmake-modules https://invent.kde.org/frameworks/extra-cmake-modules.git v6.10.0 7dd28cc56c339c3f8fb356f7c53c0e8f61433d81
cmake -S extra-cmake-modules -B extra-cmake-modules/b -G Ninja -DCMAKE_INSTALL_PREFIX=/usr/local -DBUILD_TESTING=OFF \
    -DBUILD_HTML_DOCS=OFF -DBUILD_MAN_DOCS=OFF -DBUILD_QTHELP_DOCS=OFF >/dev/null
cmake --install extra-cmake-modules/b >/dev/null
traer layer-shell-qt https://invent.kde.org/plasma/layer-shell-qt.git v6.3.6 21b4d558595f4f6273923b5335349580d198d364
cmake -S layer-shell-qt -B layer-shell-qt/b -G Ninja -DCMAKE_PREFIX_PATH="$Q" -DCMAKE_INSTALL_PREFIX="$Q" \
    -DCMAKE_INSTALL_LIBDIR=lib -DKDE_INSTALL_USE_QT_SYS_PATHS=ON -DBUILD_TESTING=OFF -DCMAKE_BUILD_TYPE=Release >/dev/null
cmake --build layer-shell-qt/b >/dev/null
cmake --install layer-shell-qt/b >/dev/null
licencia layer-shell-qt LICENSES/LGPL-2.1-only.txt LICENSES/LGPL-3.0-only.txt
# (y la del Qt oficial, que también es LGPL)
cp layer-shell-qt/LICENSES/LGPL-3.0-only.txt "$H/licencias/qt-LGPL-3.0.txt"

# ── ffmpeg, libplacebo y mpv ────────────────────────────────────────────────────────────────────────────────────────
# ffmpeg con sus códecs propios y solo estas bibliotecas de fuera: x264 (crear H.264), dav1d (AV1) y VA-API (la gráfica).
export PKG_CONFIG_PATH="$FX/lib/pkgconfig:/usr/local/lib/pkgconfig:/usr/local/share/pkgconfig"
# libva (VA-API), en /opt/fx: la de Ubuntu 20.04 (2.7) no abre la gráfica en Wayland ni en Xwayland y no reconoce los
# controladores de vídeo de ahora (los de Mesa o Intel compilados con una libva nueva). Con DRM (la gráfica directa),
# X11 (DRI3) y Wayland. Si el sistema tiene una igual o más nueva, los lanzadores usan la suya (ver dentro.sh).
traer libva https://github.com/intel/libva.git 2.24.1 710eb465c6277ee2cac3e6948767b01eebe7e77a
meson setup libva/b libva --prefix="$FX" --libdir=lib --buildtype=release -Ddisable_drm=false -Dwith_x11=yes \
    -Dwith_glx=no -Dwith_wayland=yes -Denable_docs=false >/dev/null
ninja -C libva/b install >/dev/null
licencia libva COPYING
# dav1d (AV1): Ubuntu 20.04 no lo tiene; va en /opt/fx con ffmpeg.
traer dav1d https://code.videolan.org/videolan/dav1d.git 1.5.5 6c7bee685677fd997a431302be4fea8ea4017606
meson setup dav1d/b dav1d --prefix="$FX" --libdir=lib --buildtype=release -Denable_tools=false -Denable_tests=false \
    >/dev/null
ninja -C dav1d/b install >/dev/null
licencia dav1d COPYING
traer ffmpeg https://git.ffmpeg.org/ffmpeg.git n7.1.1 db69d06eeeab4f46da15030a80d539efb4503ca8
# (enlazando con la libva de /opt/fx, no con la de Ubuntu: la de Ubuntu no tiene vaMapBuffer2 ni vaSyncBuffer)
(cd ffmpeg && ./configure --prefix="$FX" --extra-ldflags="-L$FX/lib -Wl,-rpath-link,$FX/lib" --enable-shared --disable-static --disable-doc --disable-debug --disable-ffplay \
    --disable-autodetect --enable-gpl --enable-libx264 --enable-libdav1d --enable-vaapi --enable-libdrm --enable-zlib \
    --enable-pthreads --enable-iconv >/dev/null && make -j"$nucleos" >/dev/null && make install >/dev/null)
licencia ffmpeg LICENSE.md COPYING.GPLv2 COPYING.LGPLv2.1
traer libplacebo https://code.videolan.org/videolan/libplacebo.git v7.351.0 3188549fba13bbdf3a5a98de2a38c2e71f04e21e
meson setup libplacebo/b libplacebo --prefix="$FX" --libdir=lib --buildtype=release -Dvulkan=disabled -Dopengl=enabled \
    -Dglslang=disabled -Dshaderc=disabled -Dlcms=disabled -Ddovi=disabled -Dlibdovi=disabled -Ddemos=false -Dtests=false \
    -Dd3d11=disabled >/dev/null
ninja -C libplacebo/b install >/dev/null
licencia libplacebo LICENSE
# La biblioteca de PulseAudio para los programas (no el servidor: el sonido va al del sistema, PulseAudio o PipeWire).
# La de Ubuntu 20.04 pide libwrap, que pide libnsl.so.1, que RHEL 9 y openSUSE Leap 15 ya no tienen: esta, sin ellas.
traer pulseaudio https://gitlab.freedesktop.org/pulseaudio/pulseaudio.git v17.0 1f020889c9aa44ea0f63d7222e8c2b62c3f45f68
meson setup pulseaudio/b pulseaudio --prefix="$FX" --libdir=lib --buildtype=release -Ddaemon=false -Dclient=true \
    -Ddoxygen=false -Dman=false -Dtests=false -Ddatabase=simple -Dtcpwrap=disabled -Dasyncns=disabled -Dsystemd=disabled \
    -Dx11=disabled -Dglib=disabled -Dgtk=disabled -Dgsettings=disabled -Davahi=disabled -Dbluez5=disabled \
    -Dalsa=disabled -Dudev=disabled -Dopenssl=disabled -Dorc=disabled -Dsoxr=disabled -Dspeex=disabled -Dfftw=disabled \
    -Djack=disabled -Dlirc=disabled -Dwebrtc-aec=disabled -Dgstreamer=disabled -Delogind=disabled -Dvalgrind=disabled \
    -Dsamplerate=disabled -Ddbus=enabled -Dbashcompletiondir=no -Dzshcompletiondir=no >/dev/null
ninja -C pulseaudio/b install >/dev/null
licencia pulseaudio LICENSE LGPL
# libdisplay-info (la pide el DRM de mpv; Ubuntu 20.04 no la tiene), en /opt/fx.
traer libdisplay-info https://gitlab.freedesktop.org/emersion/libdisplay-info.git 0.2.0 66b802d05b374cd8f388dc6ad1e7ae4f08cb3300
meson setup libdisplay-info/b libdisplay-info --prefix="$FX" --libdir=lib --buildtype=release >/dev/null
ninja -C libdisplay-info/b install >/dev/null
licencia libdisplay-info LICENSE
# mpv: la ventana de X11 (con xwinwrap), libmpv (para mpvpaper) y el sonido por PulseAudio (también con PipeWire). Con
# Wayland y DRM para que mpvpaper decodifique con la gráfica: VA-API en Wayland (vaapi-wayland: mpvpaper le da a libmpv
# su pantalla de Wayland) y el paso del vídeo de la gráfica a OpenGL sin copiarlo (dmabuf-interop-gl, que solo se
# compila con DRM). Sin ellos, en Wayland todos los vídeos se decodificaban con el procesador.
traer mpv https://github.com/mpv-player/mpv.git v0.40.0 e48ac7ce08462f5e33af6ef9deeac6fa87eef01e
LDFLAGS="-L$FX/lib -Wl,-rpath-link,$FX/lib" meson setup mpv/b mpv --prefix="$FX" --libdir=lib --buildtype=release -Dlibmpv=true -Dcplayer=true -Dlua=disabled \
    -Djavascript=disabled -Dlibarchive=disabled -Dlibbluray=disabled -Ddvdnav=disabled -Dcdda=disabled -Drubberband=disabled \
    -Dzimg=disabled -Duchardet=disabled -Dlcms2=disabled -Djpeg=disabled -Dvulkan=disabled -Dshaderc=disabled \
    -Dspirv-cross=disabled -Dalsa=disabled -Djack=disabled -Dpipewire=disabled -Dsdl2-audio=disabled -Dopenal=disabled \
    -Dsndio=disabled -Dpulse=enabled -Dx11=enabled -Dwayland=enabled -Degl=enabled -Dgl=enabled -Dvaapi=enabled \
    -Ddrm=enabled -Dvaapi-wayland=enabled -Dvaapi-drm=enabled -Dvaapi-x11=enabled -Dmanpage-build=disabled -Dhtml-build=disabled >/dev/null
LD_LIBRARY_PATH="$FX/lib" ninja -C mpv/b install >/dev/null
licencia mpv LICENSE.GPL LICENSE.LGPL
cp "$FX/bin/mpv" "$FX/bin/ffmpeg" "$FX/bin/ffprobe" "$H/bin/"

# ── Programas del fondo ─────────────────────────────────────────────────────────────────────────────────────────────
export PKG_CONFIG_PATH="$FX/lib/pkgconfig:/usr/local/lib/pkgconfig:/usr/local/share/pkgconfig" LDFLAGS="-Wl,-rpath-link,$FX/lib"
traer mpvpaper https://github.com/GhostNaN/mpvpaper.git 1.8 7342c53343bed06b22456eb45182e40e0f80ea83
meson setup mpvpaper/b mpvpaper --buildtype=release >/dev/null && ninja -C mpvpaper/b >/dev/null
cp mpvpaper/b/mpvpaper "$H/bin/"; licencia mpvpaper LICENSE
traer lswt https://git.sr.ht/~leon_plickat/lswt v2.0.0 e5466ebdc42572a0fbeab16937dca7dc7fd2f7e8
# (con las cabeceras del núcleo de /opt/kh, del Dockerfile: usa Landlock, más nuevo que las de Ubuntu 20.04)
CFLAGS="-isystem /opt/kh/usr/include -isystem /opt/kh/usr/include/x86_64-linux-gnu" LDFLAGS="-L/usr/local/lib $LDFLAGS" \
    make -C lswt >/dev/null
cp lswt/lswt "$H/bin/"; licencia lswt LICENSE
traer wlr-randr https://gitlab.freedesktop.org/emersion/wlr-randr.git v0.5.0 7d06fafc35e2d951f251a89a05d414ee726cccfd
meson setup wlr-randr/b wlr-randr --buildtype=release >/dev/null && ninja -C wlr-randr/b >/dev/null
cp wlr-randr/b/wlr-randr "$H/bin/"; licencia wlr-randr LICENSE
traer swaybg https://github.com/swaywm/swaybg.git v1.2.2 a59ea3dbe543b44177ad1b5bdb4afa1c5be9b9d2
meson setup swaybg/b swaybg --buildtype=release -Dman-pages=disabled >/dev/null && ninja -C swaybg/b >/dev/null
cp swaybg/b/swaybg "$H/bin/"; licencia swaybg LICENSE
traer xwinwrap https://github.com/Aaahh/xwinwrap.git master 391519d3bb53e981218de41a37d1f0f95aef3d17
make -C xwinwrap >/dev/null 2>&1
cp xwinwrap/xwinwrap "$H/bin/"
sed -n '1,/\*\//p' xwinwrap/xwinwrap.c > "$H/licencias/xwinwrap-LICENSE.txt"   # (la licencia está al principio del código)
traer awww https://codeberg.org/LGFae/awww.git v0.12.1 f66e12a76dbc4c669b2f1375f78bce49f5b19d66
(cd awww && . /opt/rust/env && PKG_CONFIG_PATH="$W/pc:/usr/local/lib/pkgconfig:/usr/local/share/pkgconfig" cargo build --release --locked -q)
cp awww/target/release/awww awww/target/release/awww-daemon "$H/bin/"; licencia awww LICENSE
strip "$H/bin/"* 2>/dev/null || true

# (lo que solo sirve para compilar no va en el AppImage: su código no hace falta publicarlo)
rm -f "$H/fuentes/wayland-"*.tar.gz "$H/fuentes/extra-cmake-modules-"*.tar.gz
# (xcb-util-cursor sí va dentro: su código se queda)
cd /
rm -rf "$W"
echo "herramientas listas: $(ls "$H/bin" | tr '\n' ' ')"
