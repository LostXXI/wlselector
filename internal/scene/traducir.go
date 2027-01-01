// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

// Las opciones de las escenas en español. Primero, las traducciones que trae la propia escena (el «localization» del
// project.json: muchas vienen en español); si no, las de Wallpaper Engine; si no, se traduce aquí lo que escribió el
// autor, en inglés o en chino (casi todas las escenas del Workshop vienen así, a menudo con las dos: «显示时钟 / Show
// Clock»), con un diccionario de lo que suelen decir las opciones. Si no se entiende entera, se deja como está: mejor
// el original que una traducción a medias.

import (
	"os"
	"regexp"
	"strings"
	"unicode"
)

// localized elige de las traducciones de la escena las del español (de América, de España o cualquier otro), o las
// del inglés si no hay.
func localized(all map[string]map[string]string) map[string]string {
	lower := map[string]map[string]string{}
	for lang, m := range all {
		lower[strings.ToLower(lang)] = m
	}
	lang := Language()
	prefer := map[string][]string{"es": {"es-419", "es-es", "es-mx", "es"}, "en": {"en-us", "en-gb", "en"},
		"ja": {"ja-jp", "ja"}}[lang]
	for _, l := range prefer {
		if m := lower[l]; len(m) > 0 {
			return m
		}
	}
	for l, m := range lower {
		if strings.HasPrefix(l, lang) && len(m) > 0 {
			return m
		}
	}
	return lower["en-us"]
}

// Language es el idioma de la interfaz: es, en o ja (WLSELECTOR_LANG, que pone la ventana; es si no está).
func Language() string {
	switch l := os.Getenv("WLSELECTOR_LANG"); l {
	case "en", "ja":
		return l
	}
	return "es"
}

// lookup busca una etiqueta («user_clock») en las traducciones de la escena.
func lookup(loc map[string]string, s string) (string, bool) {
	if len(loc) == 0 || s == "" {
		return "", false
	}
	if t, ok := loc[s]; ok && t != "" {
		return t, true
	}
	k := strings.ToLower(strings.TrimSpace(s))
	for key, t := range loc {
		if strings.ToLower(key) == k && t != "" {
			return t, true
		}
	}
	return "", false
}

// toSpanish traduce una etiqueta del autor. ok es false si no se pudo (entera).
func toSpanish(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return s, false
	}
	// «中文 / English» (o al revés): primero el inglés, luego el chino
	if parts := splitBilingual(s); len(parts) > 1 {
		for _, latin := range []bool{true, false} {
			for _, p := range parts {
				if hasCJK(p) != !latin {
					continue
				}
				if t, ok := toSpanish(p); ok {
					return t, true
				}
			}
		}
		return s, false
	}
	// lo que va entre paréntesis al final («(%)», «(0-100)») se deja tal cual
	core, tail := s, ""
	if m := tailRe.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
		core, tail = strings.TrimSpace(m[1]), " "+m[2]
	}
	var t string
	var ok bool
	if hasCJK(core) {
		t, ok = fromChinese(core)
	} else {
		t, ok = fromEnglish(core)
	}
	if !ok {
		return s, false
	}
	return capitalize(t) + tail, true
}

var tailRe = regexp.MustCompile(`^(.*?)\s*(\([^()]*\)|（[^（）]*）)$`)

func splitBilingual(s string) []string {
	for _, sep := range []string{" / ", "/", " | ", "|", "：", " - "} {
		if !strings.Contains(s, sep) {
			continue
		}
		parts := strings.Split(s, sep)
		cjk, latin := false, false
		var out []string
		for _, p := range parts {
			if p = strings.TrimSpace(p); p == "" {
				continue
			}
			if hasCJK(p) {
				cjk = true
			} else if hasLetter(p) {
				latin = true
			}
			out = append(out, p)
		}
		if cjk && latin {
			return out
		}
	}
	return nil
}

func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func capitalize(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

// ── Inglés ──────────────────────────────────────────────────────────────────

// Frases enteras (en minúsculas, sin signos).
var enPhrases = map[string]string{
	"audio reactive": "reacciona al audio", "audio reactivity": "reacción al audio", "audio response": "reacción al audio",
	"reactive audio": "reacciona al audio", "audio visualizer": "visualizador de audio", "audio visualiser": "visualizador de audio",
	"media widget": "widget de música", "music widget": "widget de música", "media player": "reproductor de música",
	"music player": "reproductor de música", "now playing": "lo que suena", "media info": "información de lo que suena",
	"song info": "información de la canción", "album art": "portada del álbum", "album cover": "portada del álbum",
	"24h clock": "reloj de 24 h", "24 hour clock": "reloj de 24 h", "24h": "formato de 24 h", "24 hour": "formato de 24 h",
	"24h format": "formato de 24 h", "24 hour format": "formato de 24 h", "use 24h format": "formato de 24 h",
	"use 24 hour format": "formato de 24 h", "12h clock": "reloj de 12 h", "12h format": "formato de 12 h",
	"12 hour format": "formato de 12 h", "am pm": "AM/PM", "cinematic lut": "LUT cinematográfica", "lut": "LUT",
	"day night cycle": "ciclo de día y noche", "day and night": "día y noche", "day night": "día y noche",
	"mouse trail": "estela del ratón", "cursor trail": "estela del cursor", "mouse parallax": "paralaje con el ratón",
	"mouse follow": "sigue al ratón", "follow mouse": "sigue al ratón", "follow cursor": "sigue al cursor",
	"system audio": "audio del sistema", "system sound": "sonido del sistema", "frame rate": "fotogramas por segundo",
	"framerate": "fotogramas por segundo", "fps counter": "contador de FPS", "position x": "posición X", "position y": "posición Y",
	"x position": "posición X", "y position": "posición Y", "x offset": "desplazamiento X", "y offset": "desplazamiento Y",
	"offset x": "desplazamiento X", "offset y": "desplazamiento Y", "light shafts": "rayos de luz", "god rays": "rayos de luz",
	"lens flare": "destello de lente", "depth of field": "profundidad de campo", "chromatic aberration": "aberración cromática",
	"color grading": "gradación de color", "colour grading": "gradación de color", "film grain": "grano de película",
	"scan lines": "líneas de escaneo", "scanlines": "líneas de escaneo", "background music": "música de fondo", "bgm": "música de fondo",
	"sound effects": "efectos de sonido", "sfx": "efectos de sonido", "music volume": "volumen de la música",
	"day of week": "día de la semana", "day of the week": "día de la semana", "date format": "formato de fecha",
	"time format": "formato de hora", "language": "idioma", "on": "activado", "off": "desactivado", "none": "ninguno",
	"default": "por defecto", "auto": "automático", "automatic": "automático", "custom": "personalizado", "random": "aleatorio",
	"low": "baja", "medium": "media", "high": "alta", "very high": "muy alta", "ultra": "ultra", "always": "siempre",
	"never": "nunca", "english": "inglés", "chinese": "chino", "japanese": "japonés", "korean": "coreano", "spanish": "español",
	"simplified chinese": "chino simplificado", "traditional chinese": "chino tradicional", "left": "izquierda",
	"right": "derecha", "center": "centro", "centre": "centro", "top": "arriba", "bottom": "abajo", "middle": "centro",
	"top left": "arriba a la izquierda", "top right": "arriba a la derecha", "bottom left": "abajo a la izquierda",
	"bottom right": "abajo a la derecha", "enabled": "activado", "disabled": "desactivado", "yes": "sí", "no": "no",
	"credits": "créditos", "about": "acerca de", "settings": "ajustes", "options": "opciones", "general": "general",
	"day/night cycle": "ciclo de día y noche", "day/night": "día y noche", "12/24 hour": "formato de 12/24 h",
	"12/24h": "formato de 12/24 h", "light rays": "rayos de luz", "time of day": "hora del día",
	"advanced": "avanzado", "other": "otros", "misc": "otros", "extras": "extras", "audio": "audio", "none selected": "ninguno",
}

var enVerbs = map[string]string{
	"show": "mostrar", "display": "mostrar", "enable": "activar", "use": "usar", "activate": "activar", "toggle": "activar",
	"hide": "ocultar", "disable": "desactivar", "invert": "invertir", "flip": "voltear", "mirror": "reflejar",
	"allow": "permitir", "play": "reproducir", "animate": "animar", "turn on": "activar",
	"turn off": "desactivar", "reverse": "invertir",
}

// Lo que va al final y manda («Motion Speed» → «Velocidad de movimiento»).
var enHeads = map[string]string{
	"speed": "velocidad", "size": "tamaño", "color": "color", "colour": "color", "colors": "colores", "colours": "colores",
	"opacity": "opacidad", "alpha": "opacidad", "transparency": "transparencia", "brightness": "brillo", "contrast": "contraste",
	"saturation": "saturación", "intensity": "intensidad", "strength": "fuerza", "power": "fuerza", "amount": "cantidad",
	"count": "cantidad", "number": "cantidad", "density": "densidad", "blur": "desenfoque", "sensitivity": "sensibilidad",
	"position": "posición", "offset": "desplazamiento", "rotation": "rotación", "angle": "ángulo", "direction": "dirección",
	"delay": "retraso", "duration": "duración", "frequency": "frecuencia", "rate": "velocidad", "length": "longitud",
	"width": "ancho", "height": "alto", "radius": "radio", "distance": "distancia", "depth": "profundidad",
	"format": "formato", "style": "estilo", "mode": "modo", "type": "tipo", "volume": "volumen", "scale": "escala",
	"glow": "resplandor", "quality": "calidad", "source": "fuente", "hue": "tono", "level": "nivel", "limit": "límite",
	"smoothing": "suavizado", "smoothness": "suavidad", "spacing": "espaciado", "thickness": "grosor", "interval": "intervalo",
	"gain": "ganancia", "threshold": "umbral", "tint": "tinte", "zoom": "zoom", "lifetime": "duración", "life": "duración",
	"visibility": "visibilidad", "font": "fuente", "language": "idioma", "amplitude": "amplitud", "range": "alcance",
	"movement": "movimiento", "motion": "movimiento", "animation": "animación", "effect": "efecto", "effects": "efectos",
	"settings": "ajustes", "options": "opciones", "shape": "forma", "layout": "disposición", "theme": "tema",
}

var enNouns = map[string]string{
	"audio": "audio", "sound": "sonido", "sounds": "sonidos", "music": "música", "song": "canción", "volume": "volumen",
	"clock": "reloj", "time": "hora", "date": "fecha", "day": "día", "week": "semana", "weekday": "día de la semana",
	"month": "mes", "year": "año", "seconds": "segundos", "second": "segundos", "minutes": "minutos", "hours": "horas",
	"hour": "hora", "particles": "partículas", "particle": "partículas", "rain": "lluvia", "raindrops": "gotas de lluvia",
	"drops": "gotas", "snow": "nieve", "fog": "niebla", "mist": "neblina", "smoke": "humo", "fire": "fuego", "water": "agua",
	"waves": "ondas", "wave": "ondas", "ripples": "ondas", "ripple": "ondas", "light": "luz", "lights": "luces",
	"glow": "resplandor", "bloom": "resplandor", "shadow": "sombra", "shadows": "sombras", "sky": "cielo", "clouds": "nubes",
	"cloud": "nubes", "stars": "estrellas", "star": "estrellas", "sun": "sol", "moon": "luna", "petals": "pétalos",
	"petal": "pétalos", "sakura": "flores de cerezo", "leaves": "hojas", "flowers": "flores", "butterflies": "mariposas",
	"birds": "pájaros", "character": "personaje", "background": "fondo", "foreground": "primer plano", "text": "texto",
	"font": "fuente", "title": "título", "artist": "artista", "album": "álbum", "cover": "portada", "lyrics": "letra",
	"progress": "progreso", "bar": "barras", "bars": "barras", "rainbow": "arcoíris", "rays": "rayos", "track": "pista", "tracks": "pistas", "playlist": "lista de reproducción", "spectrum": "espectro", "visualizer": "visualizador",
	"visualiser": "visualizador", "equalizer": "ecualizador", "mouse": "ratón", "cursor": "cursor", "trail": "estela",
	"parallax": "paralaje", "camera": "cámara", "shake": "temblor", "motion": "movimiento", "movement": "movimiento",
	"animation": "animación", "effect": "efecto", "effects": "efectos", "filter": "filtro", "overlay": "capa superpuesta",
	"vignette": "viñeta", "noise": "ruido", "grain": "grano", "color": "color", "colour": "color", "hue": "tono",
	"widget": "widget", "media": "música", "player": "reproductor", "info": "información", "information": "información",
	"weather": "clima", "temperature": "temperatura", "battery": "batería", "cpu": "CPU", "fps": "FPS", "hud": "HUD",
	"ui": "interfaz", "interface": "interfaz", "logo": "logo", "border": "borde", "frame": "marco", "line": "línea",
	"lines": "líneas", "circle": "círculo", "ring": "anillo", "atmosphere": "ambiente", "ambience": "ambiente",
	"ambient": "ambiente", "reaction": "reacción", "beat": "ritmo", "bass": "graves", "microphone": "micrófono",
	"system": "sistema", "lighting": "iluminación", "reflection": "reflejo", "reflections": "reflejos",
	"refraction": "refracción", "lens": "lente", "flare": "destello", "sparkles": "destellos", "sparkle": "destellos",
	"dust": "polvo", "bubbles": "burbujas", "fish": "peces", "eyes": "ojos", "eye": "ojos", "blink": "parpadeo",
	"blinking": "parpadeo", "hair": "pelo", "breath": "respiración", "breathing": "respiración", "tail": "cola",
	"wings": "alas", "sway": "balanceo", "wind": "viento", "master": "general", "image": "imagen", "picture": "imagen",
	"video": "vídeo", "scene": "escena", "night": "noche", "city": "ciudad", "street": "calle", "train": "tren",
	"station": "estación", "window": "ventana", "screen": "pantalla", "layer": "capa", "glitch": "glitch",
	"neon": "neón", "snowflakes": "copos de nieve", "lightning": "rayos", "thunder": "truenos",
	"fireflies": "luciérnagas", "embers": "brasas", "sparks": "chispas", "glass": "cristal", "tree": "árbol",
	"trees": "árboles", "grass": "hierba", "ocean": "océano", "sea": "mar", "river": "río", "lake": "lago",
	"waterfall": "cascada", "car": "coche", "cars": "coches", "bird": "pájaros", "cat": "gato", "dog": "perro",
	"umbrella": "paraguas", "petalfall": "lluvia de pétalos", "date/time": "fecha y hora", "calendar": "calendario",
	"greeting": "saludo", "quote": "frase", "name": "nombre", "username": "nombre de usuario",
	"depth": "profundidad", "blur": "desenfoque", "zoom": "zoom", "rotation": "rotación", "lut": "LUT",
	"touch": "toque", "click": "clic", "interaction": "interacción", "tilt": "inclinación", "bounce": "rebote",
}

var enAdjectives = map[string]string{
	"horizontal": "horizontal", "vertical": "vertical", "global": "general", "main": "principal",
	"secondary": "secundario", "custom": "personalizado", "random": "aleatorio", "extra": "extra", "dynamic": "dinámico",
	"static": "estático", "ambient": "ambiental", "digital": "digital", "analog": "analógico", "minimal": "minimalista",
	"minimalist": "minimalista", "reactive": "reactivo", "interactive": "interactivo", "rgb": "RGB", "simple": "simple",
}

var enSplit = regexp.MustCompile(`[^\p{L}\p{N}³²/]+`)

func fromEnglish(s string) (string, bool) {
	words := enSplit.Split(strings.ToLower(s), -1)
	words = slicesCompact(words)
	if len(words) == 0 {
		return "", false
	}
	phrase := strings.Join(words, " ")
	if t, ok := enPhrases[phrase]; ok {
		return t, true
	}
	// «Show X», «Enable X»
	for _, n := range []int{2, 1} {
		if len(words) > n {
			if v, ok := enVerbs[strings.Join(words[:n], " ")]; ok {
				if rest, ok := enPhrase(words[n:]); ok {
					return v + " " + rest, true
				}
			}
		}
	}
	// «X on/off», «X toggle», «X enabled»
	if n := len(words); n > 1 {
		last := words[n-1]
		if n > 2 && words[n-2] == "on" && last == "off" {
			words, last = words[:n-1], "toggle"
			n--
		}
		switch last {
		case "toggle", "switch", "enabled", "enable", "on", "active":
			if rest, ok := enPhrase(words[:n-1]); ok {
				return "activar " + rest, true
			}
		case "visible", "visibility":
			if rest, ok := enPhrase(words[:n-1]); ok {
				return "mostrar " + rest, true
			}
		}
	}
	return enPhrase(words)
}

// enPhrase traduce un nombre con lo que lo acompaña: «rain sound volume» → «volumen de sonido de lluvia».
func enPhrase(words []string) (string, bool) {
	if len(words) == 0 {
		return "", false
	}
	phrase := strings.Join(words, " ")
	if t, ok := enPhrases[phrase]; ok {
		return t, true
	}
	if len(words) == 1 {
		if t, ok := enNouns[words[0]]; ok {
			return t, true
		}
		if t, ok := enHeads[words[0]]; ok {
			return t, true
		}
		if isNumber(words[0]) {
			return words[0], true
		}
		return "", false
	}
	for i, w := range words { // «X and Y», «X of Y»
		if (w == "and" || w == "of" || w == "&") && i > 0 && i < len(words)-1 {
			a, okA := enPhrase(words[:i])
			b, okB := enPhrase(words[i+1:])
			if !okA || !okB {
				return "", false
			}
			if w == "of" {
				return a + " de " + b, true
			}
			return a + " y " + b, true
		}
	}
	// «Audio Reactive Lights» → «luces que reaccionan al audio»
	if len(words) > 2 && words[0] == "audio" && (words[1] == "reactive" || words[1] == "reacting") {
		if rest, ok := enPhrase(words[2:]); ok {
			return rest + " que reaccionan al audio", true
		}
	}
	last := words[len(words)-1]
	// un número va con lo de antes: «layer 2» → «capa 2»
	if isNumber(last) {
		if rest, ok := enPhrase(words[:len(words)-1]); ok {
			return rest + " " + last, true
		}
		return "", false
	}
	if isNumber(words[0]) {
		if rest, ok := enPhrase(words[1:]); ok {
			return rest + " " + words[0], true
		}
		return "", false
	}
	if h, ok := enHeads[last]; ok {
		if rest, ok := enPhrase(words[:len(words)-1]); ok {
			return h + " de " + rest, true
		}
	}
	// adjetivo + nombre: «vertical offset» ya es un «head»; «main color» → «color principal»
	if a, ok := enAdjectives[words[0]]; ok {
		if rest, ok := enPhrase(words[1:]); ok {
			return rest + " " + a, true
		}
	}
	if len(words) == 2 {
		a, okA := enNouns[words[0]]
		b, okB := enNouns[words[1]]
		if okA && okB {
			return b + " de " + a, true
		}
	}
	return "", false
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) && r != '³' && r != '²' {
			return false
		}
	}
	return true
}

func slicesCompact(words []string) []string {
	out := words[:0]
	for _, w := range words {
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

// ── Chino ───────────────────────────────────────────────────────────────────

// Frases enteras.
var zhPhrases = map[string]string{
	"24小时制": "formato de 24 h", "12小时制": "formato de 12 h", "小时制": "formato de hora", "音乐播放时": "cuando suena música",
	"系统声音": "sonido del sistema", "系统音频": "audio del sistema", "日期与时间": "fecha y hora", "日期和时间": "fecha y hora",
	"日夜状态": "día o noche", "日夜": "día y noche", "昼夜": "día y noche", "三段音频强度": "intensidad del audio en tres bandas",
	"主频谱": "espectro principal", "频谱声音来源": "de dónde sale el sonido del espectro", "音乐小窗": "widget de música",
	"电影": "cine", "调色": "gradación de color", "音频响应": "reacciona al audio", "音频变颜色条": "barras de audio que cambian de color",
	"音频滑动条": "barra deslizante de audio", "开": "activado", "关": "desactivado", "开启": "activado", "关闭": "desactivado",
	"无": "ninguno", "默认": "por defecto", "自动": "automático", "随机": "aleatorio", "自定义": "personalizado",
	"低": "baja", "中": "media", "高": "alta", "左": "izquierda", "右": "derecha", "上": "arriba", "下": "abajo", "居中": "centro",
	"中文": "chino", "英文": "inglés", "日文": "japonés", "简体中文": "chino simplificado", "繁体中文": "chino tradicional",
	"雨量": "cantidad de lluvia", "樱花飘落": "lluvia de flores de cerezo", "花瓣飘落": "lluvia de pétalos",
	"生命周期": "duración", "播放速率": "velocidad de reproducción", "动画速率": "velocidad de la animación",
	"鼠标轨迹": "estela del ratón", "鼠标花瓣轨迹": "estela de pétalos del ratón", "鼠标视差": "paralaje con el ratón", "视差": "paralaje", "鼠标跟随": "sigue al ratón", "跟随鼠标": "sigue al ratón",
}

var zhWords = map[string]string{
	"音频": "audio", "音乐": "música", "声音": "sonido", "音效": "efectos de sonido", "雨声": "sonido de lluvia", "雨": "lluvia",
	"时钟": "reloj", "时间": "hora", "日期": "fecha", "星期": "día de la semana", "秒": "segundos", "组件": "widget",
	"小窗": "widget", "窗口": "ventana", "颜色": "color", "色": "color", "文字": "texto", "字体": "fuente", "鼠标": "ratón",
	"光标": "cursor", "轨迹": "estela", "拖尾": "estela", "花瓣": "pétalos", "樱花": "flores de cerezo", "粒子": "partículas",
	"氛围": "ambiente", "背景": "fondo", "人物": "personaje", "角色": "personaje", "特效": "efectos", "效果": "efecto",
	"光效": "efectos de luz", "光": "luz", "灯光": "luces", "阴影": "sombra", "模糊": "desenfoque", "天气": "clima",
	"雪": "nieve", "星星": "estrellas", "云": "nubes", "烟": "humo", "火": "fuego", "水": "agua", "波纹": "ondas",
	"镜头": "cámara", "摄像机": "cámara", "晃动": "balanceo", "频谱": "espectro", "歌词": "letra", "封面": "portada",
	"进度条": "barra de progreso", "可视化": "visualizador", "条": "barras", "柱": "barras", "滑动条": "barra deslizante",
	"系统": "sistema", "主": "principal", "来源": "fuente", "状态": "estado", "模式": "modo", "样式": "estilo",
	"语言": "idioma", "电影": "cine", "调色": "gradación de color", "滤镜": "filtro", "暗角": "viñeta", "噪点": "ruido",
	"反射": "reflejo", "倒影": "reflejo", "折射": "refracción", "泛光": "resplandor", "辉光": "resplandor", "发光": "resplandor",
	"呼吸": "respiración", "眨眼": "parpadeo", "头发": "pelo", "尾巴": "cola", "翅膀": "alas", "风": "viento", "动画": "animación",
	"动作": "movimiento", "运动": "movimiento", "视差": "paralaje", "天空": "cielo", "月亮": "luna", "太阳": "sol",
	"萤火虫": "luciérnagas", "蝴蝶": "mariposas", "鸟": "pájaros", "鱼": "peces", "闪电": "rayos", "雷": "truenos",
	"音量": "volumen", "电量": "batería", "电池": "batería", "帧率": "fotogramas por segundo", "图片": "imagen",
	"视频": "vídeo", "播放器": "reproductor", "标题": "título", "歌手": "artista", "专辑": "álbum", "天": "día",
	"夜": "noche", "白天": "día", "夜晚": "noche", "城市": "ciudad", "街道": "calle", "电车": "tren", "车站": "estación",
	"玻璃": "cristal", "互动": "interacción", "点击": "clic", "触摸": "toque", "HUD": "HUD", "UI": "interfaz", "LUT": "LUT",
	"logo": "logo", "标志": "logo", "水印": "marca de agua", "边框": "borde", "线条": "líneas", "圆环": "anillo",
	"数字": "números", "年": "año", "月": "mes", "天数": "días",
}

// Lo que va al final y manda («文字颜色» → «color de texto»).
var zhHeads = map[string]string{
	"颜色": "color", "不透明度": "opacidad", "透明度": "transparencia", "大小": "tamaño", "尺寸": "tamaño", "数量": "cantidad",
	"速度": "velocidad", "速率": "velocidad", "音量": "volumen", "强度": "intensidad", "灵敏度": "sensibilidad",
	"亮度": "brillo", "对比度": "contraste", "饱和度": "saturación", "位置": "posición", "来源": "fuente", "状态": "estado",
	"模式": "modo", "样式": "estilo", "缩放": "escala", "旋转": "rotación", "角度": "ángulo", "方向": "dirección",
	"偏移": "desplazamiento", "延迟": "retraso", "时长": "duración", "频率": "frecuencia", "长度": "longitud",
	"宽度": "ancho", "高度": "alto", "半径": "radio", "距离": "distancia", "密度": "densidad", "范围": "alcance",
	"格式": "formato", "类型": "tipo", "风格": "estilo", "幅度": "amplitud", "大小比例": "escala", "水平": "horizontal",
	"垂直": "vertical", "飘落": "caída", "量": "cantidad", "横向": "horizontal", "纵向": "vertical", "生命周期": "duración", "寿命": "duración",
}

var zhVerbs = map[string]string{
	"显示": "mostrar", "开启": "activar", "启用": "activar", "打开": "activar", "隐藏": "ocultar", "关闭": "desactivar",
	"禁用": "desactivar", "播放": "reproducir", "使用": "usar", "切换": "cambiar",
}

var zhMarks = map[string]bool{"开关": true, "总开关": true, "另一个": true, "另一": true, "的": true, "与": true, "和": true, "及": true}

func fromChinese(s string) (string, bool) {
	s = strings.Join(strings.Fields(s), "")
	if t, ok := zhPhrases[s]; ok {
		return t, true
	}
	toks, ok := segment(s)
	if !ok || len(toks) == 0 {
		return "", false
	}
	verb, master, other := "", false, false
	if v, ok := zhVerbs[toks[0]]; ok && len(toks) > 1 {
		verb, toks = v, toks[1:]
	}
	var rest []string
	for _, t := range toks {
		switch t {
		case "开关":
			if verb == "" {
				verb = "activar"
			}
		case "总开关":
			master = true
			if verb == "" {
				verb = "activar"
			}
		case "另一个", "另一":
			other = true
		case "的":
		default:
			rest = append(rest, t)
		}
	}
	np, ok := zhPhrase(rest)
	if !ok {
		return "", false
	}
	out := np
	if verb != "" {
		out = verb + " " + np
	}
	switch {
	case other && master:
		out += " (otro, general)"
	case other:
		out += " (otro)"
	case master:
		out += " (general)"
	}
	return out, true
}

// zhPhrase traduce un nombre con lo que lo acompaña: en chino lo que manda va al final («鼠标轨迹» → «estela de ratón»).
func zhPhrase(toks []string) (string, bool) {
	if len(toks) == 0 {
		return "", false
	}
	joined := strings.Join(toks, "")
	if t, ok := zhPhrases[joined]; ok {
		return t, true
	}
	for i, t := range toks { // «A与B» → «A y B»
		if t == "与" || t == "和" || t == "及" {
			a, okA := zhPhrase(toks[:i])
			b, okB := zhPhrase(toks[i+1:])
			if okA && okB {
				return a + " y " + b, true
			}
			return "", false
		}
	}
	if len(toks) == 1 {
		if t, ok := zhWords[toks[0]]; ok {
			return t, true
		}
		if t, ok := zhHeads[toks[0]]; ok {
			return t, true
		}
		if !hasCJK(toks[0]) {
			return toks[0], true
		}
		return "", false
	}
	last := toks[len(toks)-1]
	head, ok := zhHeads[last]
	if !ok {
		head, ok = zhWords[last]
	}
	if !ok {
		if hasCJK(last) {
			return "", false
		}
		head = last
	}
	rest, ok := zhPhrase(toks[:len(toks)-1])
	if !ok {
		return "", false
	}
	return head + " de " + rest, true
}

var zhLongest = func() int {
	n := 0
	for _, m := range []map[string]string{zhPhrases, zhWords, zhHeads, zhVerbs} {
		for k := range m {
			n = max(n, len([]rune(k)))
		}
	}
	return n
}()

// segment parte el texto en palabras conocidas (la más larga primero). Lo que no es chino (números, «HUD») va junto.
func segment(s string) ([]string, bool) {
	rs := []rune(s)
	var out []string
	for i := 0; i < len(rs); {
		if !unicode.Is(unicode.Han, rs[i]) {
			j := i
			for j < len(rs) && !unicode.Is(unicode.Han, rs[j]) {
				j++
			}
			if w := strings.TrimSpace(string(rs[i:j])); w != "" {
				out = append(out, w)
			}
			i = j
			continue
		}
		found := false
		for n := min(zhLongest, len(rs)-i); n > 0; n-- {
			w := string(rs[i : i+n])
			if _, ok := zhWords[w]; ok || zhMarks[w] || zhHeads[w] != "" || zhVerbs[w] != "" || zhPhrases[w] != "" {
				out = append(out, w)
				i += n
				found = true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
	return out, true
}
