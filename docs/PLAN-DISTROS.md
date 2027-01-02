# Plan: WLSelector en todas las distribuciones y escritorios

Objetivo: que WLSelector funcione **igual de bien que en Void + KDE Plasma** en cualquier distribución de Linux de
escritorio y en los escritorios más usados. Empezado el 2026-12-26.

Leyenda: `[ ]` pendiente · `[~]` en curso · `[x]` hecho · **(Lost)** necesita algo de Lost.

## Punto de partida (0.2.2)

| | Funciona | Falta |
|---|---|---|
| `install.sh` | Void, Arch/Artix (solo wlroots), Debian 13 (solo KDE) | Fedora, openSUSE, Ubuntu con otros escritorios, Gentoo, Solus… |
| AppImage | glibc ≥ 2.38 | Debian 12, Ubuntu 22.04, Mint 21, RHEL/Alma/Rocky 9; musl; ARM |
| Escritorios | KDE, MATE, XFCE, LXQt, niri, Wayfire, sway, labwc, Hyprland, gestores de X11 | GNOME, Cinnamon, Budgie, COSMIC (en GNOME intenta el modo de KDE y falla sin avisar) |
| Programas de fuera | Los instala el usuario | mpvpaper, xwinwrap, awww, lswt… no están en Fedora, openSUSE ni Ubuntu: sin ellos no hay vídeos ni escenas |

Programas del sistema que usa WLSelector para dibujar el fondo, con su licencia:

| Programa | Para qué | Licencia |
|---|---|---|
| mpvpaper | vídeos y escenas en Wayland (wlroots, niri) | GPL-3.0+ |
| mpv | vídeos y escenas en X11 (con xwinwrap), sonidos de escenas | GPL-2.0+ |
| awww | imágenes en niri | GPL-3.0 |
| lswt | pausar el vídeo con ventanas a pantalla completa (wlroots) | GPL-3.0 |
| swaybg, wlr-randr, xwinwrap, xprop, xrandr | imágenes y pantallas | MIT |
| xdotool | ventanas de X11 | BSD-3 |
| wmctrl | ventanas de X11 | GPL-2.0+ |
| ffmpeg | vídeos dentro de escenas, miniaturas | LGPL/GPL según cómo se compile |

## Fase 0 — Decisiones **(Lost)**

- [x] **0.1 Programas GPL dentro del AppImage.** Lost (2026-12-26): sí, como programas aparte. La regla del proyecto es no copiar código GPL en WLSelector. Meter esos
  programas **sin cambiar y como programas aparte** (no enlazados con WLSelector) es lo que la GPL llama «agregado»:
  se permite si van con su licencia y su código fuente. WLSelector sigue siendo PolyForm. Alternativa: escribir un
  reproductor de fondos propio (fase 7) y no llevar ninguno.

## Fase 1 — AppImage universal

- [x] 1.1 Base más antigua: **Ubuntu 22.04 (glibc 2.35)** con el Qt 6.8.3 oficial (LGPL, con aqtinstall) y layer-shell-qt
  compilado contra él. Sirve en Ubuntu 22.04, Mint 21, Debian 12 y todo lo posterior. **No** en RHEL/Alma/Rocky 9
  (glibc 2.34): ffmpeg y cairo compilados en Ubuntu 22.04 piden la 2.35. Para RHEL 9 habría que construir sobre
  AlmaLinux 9, que no tiene en sus repositorios casi nada de lo que hace falta compilar: se deja para la fase 7.
- [x] 1.2 Llevar dentro, compilados en esa base (`packaging/appimage/herramientas.sh`, commits fijos): mpvpaper, mpv (libmpv), swaybg, awww, lswt, wlr-randr, xwinwrap,
  xdotool, xprop, xrandr, wmctrl y ffmpeg. Sus licencias y el enlace al código en `LICENSES/` dentro del AppImage.
- [x] 1.3 WLSelector usa primero los del sistema si los hay, y si no, los suyos (`internal/sys/herramientas.go`: se
  copian a `~/.local/share/wlselector/appimage/herramientas/` y van al final del PATH). Con los suyos, la integración
  no pide instalar nada (`install.sh`).
- [x] 1.4 Tamaño: 68 MB (0.2.2: 52 MB); los programas del fondo ocupan 50 MB copiados en la carpeta del usuario.
  El tiempo de arranque se mide en 1.6, en un equipo de verdad.
- [x] 1.5 Pruebas automáticas en contenedores (`packaging/appimage/probar-distros.sh`, sin tocar el sistema), en 21
  distribuciones: Ubuntu 22.04, 24.04 y 26.04, Linux Mint 21 y 22, Debian 12 y 13, Kali, Fedora, AlmaLinux 10,
  Rocky 10, CentOS Stream 10, openEuler 24.03, openSUSE Tumbleweed y Leap 16, Mageia, OpenMandriva, Arch, CachyOS,
  Manjaro y Void. En cada una: arranca, `cli status`, ninguna biblioteca sin encontrar, la ventana abre sin errores
  de QML (Qt sin pantalla), los programas del fondo funcionan (ffmpeg crea y decodifica un vídeo H.264, mpv lo
  reproduce) y las escenas se dibujan con el Mesa de esa distribución (por software: un fotograma suelto y en vivo
  por la tubería de mpv; los fotogramas quedan en `build/pruebas-distros/fotogramas/`).
- [ ] 1.6 Prueba de verdad en este PC (KDE) y en el de Godlike (Wayfire) **(Lost)**.

## Fase 2 — Escritorios desconocidos

- [x] 2.1 Si el escritorio no es ninguno de los soportados, avisar con claridad en vez de usar el modo de KDE.
- [x] 2.2 Modo de reserva: en X11 cualquiera, el de gestores de ventanas; en Wayland con layer-shell, el de wlroots.
- [x] 2.3 Plasma 5 (Debian 12, Ubuntu 22.04 con KDE): decir que hace falta Plasma 6, o soportarlo.

## Fase 3 — GNOME (Ubuntu, Fedora, Debian por defecto)

- [x] 3.1 Imágenes: `gsettings org.gnome.desktop.background` (claro y oscuro), varias pantallas con `spanned`, atajos
  Meta+Alt+W y Meta+Alt+D (`wlselector gnome-shortcut`), `install.sh --gnome` (`internal/gnome`). Vídeos en la sesión X11.
- [x] 3.2 Vídeos y escenas en Wayland **sin extensión**: Mutter respeta las ventanas de X11 (Xwayland) de tipo
  «escritorio» (debajo de todas, en todas las áreas de trabajo, fuera de la vista general y de Alt+Tab). El vídeo va en
  una de esas (`xwinwrap -fdt` + mpv, el vigilante sin `WAYLAND_DISPLAY` para que mpv use X11). Límite: desde X11 no se
  ven las ventanas de Wayland, así que no se pausa solo con ventanas encima (la pausa por batería sí). Si al probarlo
  no sirve, el plan B es la extensión de GNOME Shell propia.
- [ ] 3.3 Pausar con pantalla completa, varias pantallas, colores del sistema según el fondo.
- [~] 3.4 Probarlo: GNOME anidado en una ventana en este PC **(hecho, 2026-12-31)** y en una sesión real (falta).

## Fase 4 — Cinnamon, Budgie y COSMIC

- [x] 4.1 Cinnamon (X11): imágenes con `gsettings org.cinnamon.desktop.background`; vídeos como en MATE.
- [x] 4.2 Budgie: imágenes con gsettings; vídeos en X11 como GNOME/MATE y en Wayland (Budgie 10.10, sobre labwc) por
  Xwayland, como GNOME.
- [x] 4.3 COSMIC (`internal/wlr/cosmic.go`): imágenes en la configuración de cosmic-bg (archivos RON en
  `~/.config/cosmic/com.system76.CosmicBackground.{Dark,Light}/v1/`, que relee al momento; copia de los de antes en
  `~/.config/wlselector/cosmic-antes/`, devuelta al desinstalar); vídeos y escenas con mpvpaper en la capa «bottom»,
  encima de la de cosmic-bg. Atajo: a mano en sus Ajustes (se dice cómo). Formato sacado del código de cosmic-bg.
  Void no tiene COSMIC: se prueba en Fedora/Arch/Pop!_OS.
- [ ] 4.4 Probar cada uno instalado en este PC, uno por uno **(Lost: los `sudo xbps-install`)**. Cinnamon hecho en sesión real (CachyOS de Lost); faltan Budgie y COSMIC.

## Fase 5 — `install.sh` en más distribuciones (para quien compila)

- [x] 5.1 Fedora (`dnf`, con RPM Fusion para mpv y ffmpeg) y openSUSE (`zypper`).
- [x] 5.2 apt para todos los escritorios, no solo KDE (Debian 12/13, Ubuntu, Mint).
- [x] 5.3 pacman con todos los escritorios.
- [x] 5.4 Probar `--dry-run` y la instalación de dependencias en contenedores de cada una.

## Fase 6 — Cierre

- [ ] 6.1 Tabla de compatibilidad en `README.md` y `docs/APPIMAGE.md`.
- [ ] 6.2 Pruebas en equipos reales: Debian de Lost, PC de Godlike, alguno con NVIDIA **(Lost)**.
- [ ] 6.3 Versión 0.3.0 **(Lost: subir a git y publicar)**.

## Fase 7 — Más adelante (solo si hace falta)

- Reproductor de fondos propio (capa de Wayland y ventana de X11 ya existen en `internal/wl` y `internal/xwin`):
  quitaría mpvpaper, awww, swaybg y xwinwrap de golpe.
- musl (Alpine, Void-musl, Chimera), NixOS, ARM (aarch64).

## Registro

- 2026-12-26: plan escrito. Licencias revisadas (tabla de arriba).
- 2026-12-26: fase 1 en marcha. Probado a mano en un contenedor de Ubuntu 22.04: Qt 6.8.3 oficial, layer-shell-qt
  6.3.6, WLSelector, ffmpeg 7.1.1 (solo con x264, dav1d y VA-API), libva 2.24.1, libdisplay-info 0.2, libplacebo 7.351, mpv 0.40 (con Wayland y DRM, para VA-API en mpvpaper), mpvpaper 1.8, lswt,
  wlr-randr 0.5, swaybg 1.2.2, xwinwrap y awww 0.12.1. Los programas del fondo con sus bibliotecas: 49 MB (17 MB
  comprimidos; con el ffmpeg de Ubuntu eran 218 MB). Todo pide glibc 2.34 como mucho.
- 2026-12-26: fase 2 hecha: `internal/wl` sabe si el compositor tiene capas de fondo; un escritorio desconocido usa lo
  de wlroots (Wayland con capas) o lo de X11, y GNOME/Cinnamon/Budgie… dicen que aún no se puede (`backend.NoDesktop`).
- 2026-12-26: fase 1 hecha (falta la prueba en equipos reales, 1.6). Fallos que salieron en los contenedores y se
  arreglaron: layer-shell-qt pedía libOpenGL.so.0 sin usarla (se quita esa dependencia), swaybg necesitaba
  gdk-pixbuf (va dentro), mpv y mpvpaper pedían libsystemd y Void no tiene systemd (va dentro), y Qt pedía
  libgthread, que openSUSE tiene en un paquete aparte (va dentro). AlmaLinux 9 queda fuera (glibc 2.34).
- 2026-12-26: fase 5 hecha. `install.sh --dry-run --deps-only` probado en contenedores con los 5 tipos de escritorio
  (KDE, MATE, X11, niri, wlroots): en Fedora, openSUSE Tumbleweed, Debian 13 y Arch existen todos los paquetes que
  pide; en Ubuntu 24.04 dice que su Qt 6.4 es demasiado antiguo y que use el AppImage. Lo que no está en los
  repositorios (xwinwrap, mpvpaper, awww, lswt según la distribución) lo avisa. Plasma 5 dice que hace falta Plasma 6.
- 2026-12-26: README y `docs/APPIMAGE.md` al día (glibc 2.35, los programas que lleva dentro, tabla de dónde funciona).
- 2026-12-26: fase 3.1 hecha y parte de la 4: `internal/gnome` pone las imágenes en GNOME, Cinnamon y Budgie con
  gsettings, y en sus sesiones X11 también vídeos y escenas (xwinwrap + mpv, como en MATE). Probado con pruebas
  automáticas y simulando cada escritorio en este PC (gsettings en memoria, sin tocar KDE). En GNOME con Wayland dice
  que los vídeos aún no se pueden (falta la extensión, 3.2). Falta probarlo en los escritorios de verdad (3.4, 4.4).
- 2026-12-31: 3.2 sin extensión: los vídeos y escenas de GNOME, Cinnamon y Budgie en Wayland van por Xwayland, en
  una ventana de tipo «escritorio» (`internal/gnome`). 4.3: COSMIC (`internal/wlr/cosmic.go`, con pruebas). README,
  `docs/APPIMAGE.md`, `docs/DETALLES.md`, `install.sh` y los avisos de Ajustes al día. Falta probarlo todo en los
  escritorios de verdad (3.4, 4.4).
- 2026-12-31: GNOME 48.7 anidado (`gnome-shell --nested --wayland`, HOME falso) en este PC: imagen (claro y oscuro),
  vídeo y escena en vivo por Xwayland, debajo de las ventanas, fuera de Alt+Tab y del dock; en la vista general se ve el
  fotograma. Atajos Meta+Alt+W/D registrados y `desktop-reset` deja el fondo de GNOME. Al gnome-shell de Void le faltan
  dependencias (los typelib de Gdm y Geoclue y los esquemas de gdm y gnome-settings-daemon): se sacaron de sus paquetes
  a la carpeta de pruebas, sin instalarlos. Aparte (pasa en todos los escritorios): si el dibujo de una escena se cae
  (p. ej. sin Wallpaper Engine), el fondo queda negro hasta poner otro.
- 2026-12-31: Budgie 10.9 en Xephyr: WLSelector lo reconoce (`budgie`, vídeo y pausa sí) y pone la imagen en gsettings,
  pero budgie-wm no administra ventanas sin aceleración en Xephyr (pantalla negra), así que no se pudo ver. Cinnamon
  (Muffin, de la misma familia) fallaría igual: no se instaló. Quedan para un equipo o una sesión de verdad.
- 2026-12-31: si el dibujo de una escena en vivo no puede empezar o se cae (sin Wallpaper Engine, escena rota, sin
  gráfica), mpv recibe la vista previa de la escena quieta (`internal/scene/still.go`) en vez de quedarse en negro.
  Probado con vistas previas JPG y GIF. (En Plasma, que va por memoria compartida, no cambia nada.)
- 2026-12-31: `probar-distros.sh` con 12 distribuciones más (Ubuntu 26.04, Mint 21 y 22, Kali, AlmaLinux 10, Rocky 10,
  CentOS Stream 10, openEuler, Mageia, OpenMandriva, CachyOS y Manjaro) y un paso 5: las escenas (con los archivos de
  Wallpaper Engine y una escena montados solo para leer). En las RPM se instalan las bibliotecas por su nombre (igual
  en todas) y de una vez; cada distro tiene como mucho una hora. En CachyOS no se pide zlib (trae zlib-ng-compat).
- 2026-12-31: `install.sh` en Arch y derivadas: lo «de AUR» que esté en los repositorios de la distribución se instala
  con pacman (CachyOS trae mpvpaper en el suyo). Simulado en un contenedor de CachyOS con KDE: encuentra todos los
  paquetes y ofrece el complemento de vídeo de Plasma.
- 2026-12-31 (pedido por Lost): las escenas se dibujan en la gráfica **dedicada** si el equipo tiene dos
  (`internal/gpu/dedicada.go`: NVIDIA y Arc siempre; AMD si hay una Intel integrada o, entre dos AMD, la de más memoria
  propia; nouveau no). EGL la abre por su nodo con `EGL_EXT_platform_device`; si falla, la de Mesa. Ajustes → Wallpapers → Escenas
  dice con cuál se dibujan y, con dos, deja elegir la integrada (batería). Probado en este PC (una Intel: se abre por
  su nodo y dibuja); con dos gráficas y con el controlador de NVIDIA, solo con pruebas simuladas: falta un equipo real.
- 2026-12-31 (pedido por Lost): el selector rápido se queda **preparado** (oculto) al cerrarse; la siguiente pulsación
  lo muestra en unos 25 ms (antes 600–800 ms con el AppImage). El lanzador de `--integrar` le avisa con una señal sin
  montar el AppImage; `install.sh` cierra el de la versión anterior. Casilla para apagarlo en Ajustes. Probado en este
  PC en Wayland (KDE) y en X11 por Xwayland. Al iniciar sesión queda preparado oculto (`--hud --oculto`, autostart XDG):
  la primera pulsación, 80 ms. Reescribirlo en Rust no ayudaría: la versión en Rust también usaba Qt y tardaba 262 ms.
- 2027-01-01: el AppImage se construye sobre **Ubuntu 20.04** (glibc 2.31; necesita 2.30): Wayland 1.23,
  xcb-util-cursor, dav1d y el cliente de PulseAudio 17 (sin tcpwrap, que en RHEL 9 y Leap 15 pedía libnsl) se compilan
  desde su código. `AppRun` avisa en una ventana si la glibc es más antigua. **29 de 29 distribuciones bien**, con la
  escena dibujada en cada una (fotogramas revisados): Ubuntu 20.04–26.04, Mint 20–22, Debian 11–13 (desde la 0.3.15,
  Debian solo desde la 13: Lost, 2027-01-02, «nadie usa Debian por debajo del 13»; son 27), Kali, Slackware
  15.0 y -current, Fedora, AlmaLinux y Rocky 9 y 10, CentOS Stream 10, openEuler, openSUSE Leap 15.6, Leap 16 y
  Tumbleweed, Mageia, OpenMandriva, Arch, CachyOS, Manjaro y Void. (Mageia y CachyOS, repetidas: la primera vez falló
  la red del contenedor.) En Slackware hace falta la serie `llvm` para las escenas (la trae una instalación completa).
- 2027-01-01: **Cinnamon 6.8 en una sesión real** (CachyOS de Lost, Wayland, portátil Intel + GTX 1050 con una pantalla
  externa): Cinnamon ya pone un fondo por pantalla (`picture-uri-list` con el conector de cada una y
  `background-mode 'independent'`), así que se usa eso en vez de la imagen compuesta (que salía entera y encogida en
  cada pantalla); se guarda y se devuelve lo que había. En Wayland los iconos de Nemo tapan la ventana de la escena y
  Xwayland no sabe dónde está el ratón: se le pregunta a Cinnamon por D-Bus (`org.Cinnamon.Eval`, ~30 veces por
  segundo). La escena se dibujó con la GTX 1050 (primera prueba real con dos gráficas). Confirmado por Lost.
- 2027-01-01: las escenas ocultan lo que cuelga de un grupo oculto (como Wallpaper Engine); los interruptores de cada
  escena salen con lo que hacen (reproductor de música, reloj, FPS, sonido, ratón), aunque el autor los llame
  «newproperty24»; y no se guarda ningún fondo que traiga programas escondidos (`internal/guard`), ni texturas con
  tamaños imposibles.
- 2027-01-01: **sway 1.12 y Mango 0.19.23** probados en este PC, cada uno en una ventana dentro de KDE con una carpeta
  personal falsa (capturas con wlr-screencopy y el cursor movido con swaymsg / un ratón virtual): imagen, vídeo, escena,
  ratón en la escena y selector rápido, todo bien en los dos. Mango no se reconocía (ahora sí: `XDG_CURRENT_DESKTOP=mango`,
  `MANGO_INSTANCE_SIGNATURE`; arranque y atajo en `~/.config/mango/config.conf`). En los compositores que no leen el
  autostart XDG (sway, Hyprland, labwc, niri, Mango, gestores de X11) el selector no quedaba preparado al iniciar sesión:
  ahora lo deja preparado el arranque de WLSelector (`_wlr-restore`, `_niri-restore`, `_x11-restore`).
