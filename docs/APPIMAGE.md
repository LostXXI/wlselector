# WLSelector en AppImage

El AppImage es **un solo archivo** con WLSelector, todo lo que necesita su ventana (Qt y sus módulos) y, desde la 0.3,
**los programas que dibujan el fondo** (mpv, mpvpaper, swaybg, xwinwrap, awww…) y ffmpeg: no se compila ni se instala
nada, y los vídeos y las escenas funcionan también en las distribuciones que no tienen esos programas. Si tu sistema ya
tiene alguno, WLSelector usa el tuyo.

## Requisitos

- **Linux de 64 bits (x86_64) con glibc 2.30 o más nueva** (de 2020 en adelante): Ubuntu 20.04 o posterior, Linux
  Mint 20 o posterior, Debian 13 o posterior (las anteriores no se prueban: el vídeo con la gráfica pide una
  libdrm 2.4.105 o más nueva, y Debian 11 no la tiene), Slackware 15.0 y -current, Kali, Fedora, RHEL/AlmaLinux/Rocky 9 y 10,
  CentOS Stream 10, openEuler 24.03, openSUSE Leap 15.6, Leap 16 y Tumbleweed, Mageia, OpenMandriva, Arch, CachyOS,
  Manjaro, Artix, Void, Pop!_OS, elementary OS…
  No funciona en sistemas sin glibc (Alpine, Void-musl) ni con una glibc más antigua: al abrirlo con doble clic, una
  ventana lo dice. Para saber la tuya: `ldd --version | head -1`.
- **FUSE 3** (el programa `fusermount3`), que traen casi todas. Si al abrirlo sale un error de FUSE, ábrelo así:
  `./WLSelector-*.AppImage --appimage-extract-and-run`, o instala el paquete `fuse3`.
- Un escritorio compatible: KDE Plasma 6, MATE, XFCE, LXQt, niri, Wayfire, sway, labwc, Hyprland u otro compositor
  Wayland con capas de fondo (wlr-layer-shell), o un gestor de ventanas de X11 (i3, Openbox, IceWM, JWM, bspwm,
  Fluxbox…). GNOME, Cinnamon y Budgie están en pruebas (en Wayland, los vídeos van por Xwayland).

## 1. Abrirlo

Descarga `WLSelector-<versión>-x86_64.AppImage` de [Releases](https://github.com/LostXXI/wlselector/releases) y dale
permiso para ejecutarse:

- **Con la terminal** (en la carpeta donde lo descargaste):

  ```bash
  chmod +x WLSelector-*.AppImage
  ./WLSelector-*.AppImage
  ```

- **Con el gestor de archivos:** clic derecho en el archivo → *Propiedades* → *Permisos* → marca *Es ejecutable* (o
  *Permitir ejecutar como programa*) y ábrelo con doble clic.

En **niri** y en los gestores de ventanas sin escritorio (sin iconos ni gestor de archivos) usa la terminal: es solo
la primera vez.

## 2. Integrarlo en el sistema

La primera vez, la ventana pregunta **«¿Integrar WLSelector en el sistema?»**. Pulsa **Integrar**: se abre una terminal
que hace esto (y pregunta antes de cada cosa importante):

- Copia el AppImage a `~/Applications/WLSelector.AppImage` (ya puedes borrar el que descargaste).
- Pone `wlselector` y `wlselector-gui` en `~/.local/bin` para usarlo desde la terminal, y lo añade al **menú de
  aplicaciones** con su icono.
- Registra el atajo **Meta+Alt+W** (el selector rápido) y que tu fondo vuelva al iniciar sesión.
- En KDE, instala el fondo de escenas y ofrece el plugin de vídeo (*Smart Video Wallpaper Reborn*).
- Comprueba lo poco que no trae (`yt-dlp` para los enlaces; en KDE, `kscreen-doctor`, que viene con Plasma) y, si
  falta, te lo ofrece instalar o te dice cuál es.

También desde la terminal: `./WLSelector-*.AppImage --integrar` (con `--yes`, sin preguntas).

Si no lo integras, WLSelector funciona igual cada vez que abras el AppImage, pero sin menú ni atajo.

## 3. Abrirlo después, en cada escritorio

*Meta = tecla Windows.*

| Escritorio | Cómo abrirlo | Meta+Alt+W |
|---|---|---|
| **KDE Plasma** | Lanzador de aplicaciones → busca *WLSelector* | Después de cerrar sesión y volver a entrar una vez |
| **niri** | Tu lanzador (fuzzel, el de **Mod+D** en la configuración de niri) → *WLSelector*, o `wlselector-gui` en la terminal | Al momento |
| **Wayfire, sway, labwc, Hyprland** | Tu lanzador (wofi, fuzzel, rofi…) → *WLSelector* | Al momento (en river, añádelo a mano) |
| **MATE, XFCE, LXQt** | Menú → *Preferencias* / *Configuración* → *WLSelector* | Al momento |
| **i3, Openbox, IceWM, JWM, bspwm, Fluxbox** | Tu menú o lanzador (rofi, dmenu…) → `wlselector-gui` | Al momento (en bspwm, con `sxhkd` en marcha) |

## 4. Lo que necesita cada distribución

**Nada más.** El AppImage trae los programas que dibujan el fondo y los usa solo si tu sistema no tiene los suyos:

| Escritorio | Programas (del sistema si están; si no, los del AppImage) |
|---|---|
| Todos | `ffmpeg` (miniaturas, convertir vídeos, los vídeos de las escenas) |
| KDE Plasma | `mpv` (el sonido de las escenas); los vídeos los pone el plugin de vídeo, que instala la integración |
| niri | `mpvpaper` y `awww` |
| Wayfire, sway, labwc, Hyprland… | `mpvpaper`, `swaybg`, `wlr-randr` y `lswt` |
| MATE, XFCE, LXQt y X11 | `mpv`, `xwinwrap`, `xprop`, `xdotool`, `xrandr` y `wmctrl` |

La primera vez que se abre, WLSelector los copia a `~/.local/share/wlselector/appimage/herramientas/` (unos 50 MB):
el fondo sigue en marcha cuando cierras la ventana, y el AppImage montado desaparece al cerrarlo. Al actualizar, la
copia vieja se cambia por la nueva.

Solo hay que instalar aparte, si quieres descargar fondos con enlaces (YouTube, Reddit…), **`yt-dlp`**: la integración
te lo ofrece. Sus licencias, la lista de lo que lleva y de dónde sale cada cosa están en
`usr/herramientas/LICENCIAS` dentro del AppImage; su código, en cada versión de
[Releases](https://github.com/LostXXI/wlselector/releases) (`…-codigo-herramientas.tar`).

**Steam (opcional):** para descargar fondos del Workshop de Wallpaper Engine hace falta poder ejecutar programas de 32
bits (SteamCMD lo es). La integración lo ofrece en Void, Debian/Ubuntu y Arch; en Fedora instala `glibc.i686 libgcc.i686`.

## 5. Actualizar

**Se actualiza solo (desde la 0.3.7).** Al abrir la ventana, WLSelector mira en las
[publicaciones de GitHub](https://github.com/LostXXI/wlselector/releases) si hay una versión nueva y, si la hay, lo
dice arriba: **Actualizar** la descarga, comprueba su suma (`.sha256`), la pone en lugar de la de `~/Applications` y la
vuelve a integrar sin preguntas (`--integrar --actualizar`: no instala paquetes ni pone o quita nada opcional). Después,
**Reiniciar WLSelector**. Tu biblioteca, tus ajustes y tu fondo no se tocan. Se configura en **Ajustes →
Actualizaciones**: buscar al abrir (activado), incluir las versiones de prueba (activado hasta la 1.0, porque hasta
entonces todas lo son) y **Buscar ahora**. Solo lee la lista pública de versiones: no envía nada tuyo.

**Importante:** las casillas de *Ajustes → Actualizaciones* vienen activadas. Si desmarcas «Incluir las versiones de
prueba», no te llegará ninguna versión hasta la 1.0.

A mano, como antes: descarga el AppImage nuevo y ábrelo: la ventana dice **«Este AppImage no es el integrado»** →
**Integrar este**. Desde la terminal: `./WLSelector-nuevo.AppImage --integrar`. Hace falta hacerlo así:

- **Una vez, si tienes una versión anterior a la 0.3.7**, que aún no traía el actualizador. Desde ahí se actualiza solo.
- **Si nunca lo integraste** (lo abres siempre desde Descargas): sin integrar no hay un archivo fijo que cambiar. Con
  integrarlo una vez basta.
- En la **versión portable** no hay actualizador: copia el AppImage nuevo al pendrive en lugar del viejo.

## 6. Desinstalar

```bash
wlselector-desinstalar
```

(o `~/Applications/WLSelector.AppImage --desinstalar`). Quita el AppImage, el menú, los atajos, el arranque y los
datos de WLSelector. **Tus fondos siguen en su carpeta.**

## En la terminal

Después de integrarlo, `wlselector` funciona como siempre (`wlselector status`, `wlselector apply …`). Sin integrar:
`./WLSelector-*.AppImage cli status`; la ventana con opciones, `./WLSelector-*.AppImage gui --hud`.

## Cómo funciona por dentro

- Al abrirlo, el AppImage se monta en una carpeta temporal (`/tmp/.mount_…`) que desaparece al cerrarlo. Por eso lo que
  dura más (el arranque al iniciar sesión, los atajos, los procesos que dibujan el fondo) no apunta ahí, sino a
  lanzadores fijos en `~/.local/share/wlselector/appimage/`, que abren el AppImage. WLSelector los reescribe cada vez que
  se abre: si mueves el AppImage, basta con abrirlo una vez desde el sitio nuevo.
- Lleva el Qt 6.8.3 oficial (de qt.io) y layer-shell-qt, compilados para Ubuntu 20.04. De tu sistema usa glibc, los
  drivers gráficos (OpenGL, Vulkan, VA-API), Wayland, X11, las fuentes, glib y D-Bus.
- Los programas del fondo van aparte, en `usr/herramientas`, con sus propias bibliotecas (ffmpeg 7.1 con x264, dav1d y
  VA-API; mpv 0.40 con el cliente de PulseAudio 17, Wayland, X11 y DRM; libva 2.24; libdisplay-info 0.2; mpvpaper
  1.8; swaybg 1.2; awww 0.12; lswt 2.0; wlr-randr 0.5; xwinwrap; Wayland 1.23 para los que lo piden más nuevo que el
  de Ubuntu 20.04 o Debian 11). Son programas aparte de WLSelector, sin modificar, cada uno con su licencia. Se usan
  los del sistema si los hay (en Wayfire o sway, por ejemplo, se sigue usando tu swaybg aunque el AppImage traiga awww).
- **Vídeos con la gráfica (VA-API)**: mpv va con Wayland y DRM porque sin ellos mpvpaper no puede usar la gráfica (en
  Wayland, la pantalla de Wayland para VA-API y el paso del vídeo de la gráfica a OpenGL sin copiarlo,
  `dmabuf-interop-gl`, que mpv solo compila con DRM). Antes de la 0.3.15 todos los vídeos del AppImage se decodificaban
  con el procesador en Wayland (en una Intel UHD 620, un vídeo 1080p: 49 % de un núcleo; con la gráfica, 6 %). La libva
  de Ubuntu 20.04 (la 2.7) no abre la gráfica en Wayland ni en Xwayland y no reconoce los controladores de ahora: va la
  2.24, y si el sistema tiene una igual o más nueva (se ve en el nombre del archivo: `libva.so.2.2400.0`) con sus
  cuatro partes, los lanzadores de mpv, mpvpaper, ffmpeg y ffprobe cargan la del sistema, que es la que casa con sus
  controladores de vídeo.
- El fondo de escenas de KDE (un módulo para el Qt de Plasma) está compilado con Qt 6.8: sirve con ese Qt o uno más nuevo.
- Las escenas y los vídeos usan la gráfica igual que la versión instalada.

## Construirlo

Hace falta Docker o Podman (compila dentro de Ubuntu 20.04, sea cual sea tu sistema):

```bash
packaging/appimage/construir.sh
```

Deja `dist/WLSelector-<versión>-x86_64.AppImage`, el código de los programas del fondo
(`…-codigo-herramientas.tar`) y sus sumas `.sha256`. La primera vez prepara el entorno: descarga Ubuntu 20.04, el Qt
oficial (~1 GB) y el código de mpv, ffmpeg y los demás (con su versión y su commit fijos en
`packaging/appimage/herramientas.sh`), y los compila (unos 15 minutos); también descarga el
[runtime oficial de AppImage](https://github.com/AppImage/type2-runtime), comprobando su suma.

Para probarlo en varias distribuciones sin tocar la tuya (27, en contenedores: Ubuntu 20.04, 22.04, 24.04 y 26.04, Mint
20, 21 y 22, Debian 13, Kali, Slackware 15.0 y -current, Fedora, AlmaLinux y Rocky 9 y 10, CentOS Stream 10,
openEuler, openSUSE Leap 15.6, Leap 16 y Tumbleweed, Mageia, OpenMandriva, Arch, CachyOS, Manjaro y Void; también
dibuja una escena con la gráfica por software de cada una):

```bash
packaging/appimage/probar-distros.sh dist/WLSelector-<versión>-x86_64.AppImage
```

Comprueba en cada una que arranca, que no le falta ninguna biblioteca, que la ventana abre sin errores y que los
programas del fondo funcionan (ffmpeg crea y decodifica un vídeo, mpv lo reproduce). Si tienes los archivos de
Wallpaper Engine y alguna escena, también dibuja una escena con el Mesa de cada distribución (por software), suelta y
en vivo; los fotogramas quedan en `build/pruebas-distros/fotogramas/`.
