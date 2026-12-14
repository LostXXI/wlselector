// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

// Shaders «relajados». Wallpaper Engine compila sus shaders (GLSL antiguo) a HLSL, que perdona muchas cosas que GLSL
// no: guardar un decimal en un int o en un vec2, mezclar vectores de distinto tamaño, «%» con decimales, escribir en
// una variable «varying», constantes que dependen de otras variables… Cuando un shader no compila tal cual, se
// reescribe aquí para que diga explícitamente lo que HLSL hace por su cuenta, y se vuelve a intentar.

import (
	"fmt"
	"regexp"
	"strings"
)

// relaxFuncs son las funciones que usa el código reescrito.
var relaxFuncs = func() string {
	var b strings.Builder
	b.WriteString("float nw_mod(float a, float b) { return a - b * trunc(a / b); }\n")
	b.WriteString("float nw_mod(int a, float b) { return nw_mod(float(a), b); }\n")
	b.WriteString("float nw_mod(float a, int b) { return nw_mod(a, float(b)); }\n")
	b.WriteString("int nw_mod(int a, int b) { return a - b * (a / b); }\n")
	vecs := []string{"vec2", "vec3", "vec4"}
	for _, v := range vecs {
		fmt.Fprintf(&b, "%[1]s nw_mod(%[1]s a, %[1]s b) { return a - b * trunc(a / b); }\n", v)
		fmt.Fprintf(&b, "%[1]s nw_mod(%[1]s a, float b) { return a - b * trunc(a / b); }\n", v)
	}
	// mix de vectores de distinto tamaño: HLSL se queda con el menor
	for i, a := range vecs {
		for j, c := range vecs {
			if i == j {
				continue
			}
			r := vecs[min(i, j)]
			fmt.Fprintf(&b, "%[3]s nw_mix(%[1]s a, %[2]s b, float t) { return mix(%[3]s(a), %[3]s(b), t); }\n", a, c, r)
			fmt.Fprintf(&b, "%[3]s nw_mix(%[1]s a, %[2]s b, %[3]s t) { return mix(%[3]s(a), %[3]s(b), t); }\n", a, c, r)
		}
	}
	// potencia de un número a un vector: se aplica a cada componente
	for _, v := range vecs {
		fmt.Fprintf(&b, "%[1]s nw_pow(float a, %[1]s b) { return pow(%[1]s(a), b); }\n", v)
	}
	// coordenadas de textura con más componentes: se usan las dos primeras
	b.WriteString("vec4 nw_tex2D(sampler2D s, vec2 uv) { return texture2D(s, uv); }\n")
	b.WriteString("vec4 nw_tex2D(sampler2D s, vec3 uv) { return texture2D(s, uv.xy); }\n")
	b.WriteString("vec4 nw_tex2D(sampler2D s, vec4 uv) { return texture2D(s, uv.xy); }\n")
	b.WriteString("#undef texSample2D\n#define texSample2D nw_tex2D\n")
	return b.String()
}()

var valueTypes = map[string]int{"float": 1, "int": 1, "uint": 1, "bool": 1, "vec2": 2, "vec3": 3, "vec4": 4,
	"ivec2": 2, "ivec3": 3, "ivec4": 4, "bvec2": 2, "bvec3": 3, "bvec4": 4}

var versionRe = regexp.MustCompile(`(?m)^#version 130\s*$`)

// relaxShader reescribe un shader ya armado (con su cabecera). varyings son los tipos de las variables que manda el
// shader de vértices (para el de píxeles); version400 sube a GLSL 4.00 (conversiones de int a float, inverse…).
func relaxShader(src string, fragment bool, varyings map[string]string, version400 bool) string {
	if version400 {
		src = versionRe.ReplaceAllString(src, "#version 400 compatibility")
	}
	src = dropStrayEndifs(src)
	// cada paso trabaja sobre el texto que dejó el anterior, troceado de nuevo
	src = joinTokens(relaxMod(tokenizeGLSL(src)))
	src = joinTokens(relaxDecls(tokenizeGLSL(src)))
	src = joinTokens(relaxAssigns(tokenizeGLSL(src)))
	src = joinTokens(relaxCalls(tokenizeGLSL(src)))
	src = joinTokens(relaxReturns(tokenizeGLSL(src)))
	src = joinTokens(relaxIndexes(tokenizeGLSL(src)))
	if fragment {
		src = joinTokens(relaxVaryings(tokenizeGLSL(src), varyings))
	}
	out := src
	// las funciones nuevas, tras las de la cabecera (antes de «#line 1»)
	if i := strings.Index(out, "#line 1\n"); i >= 0 {
		out = out[:i] + relaxFuncs + out[i:]
	}
	return out
}

// dropStrayEndifs quita los #endif que no cierran nada (algún shader los tiene y Wallpaper Engine los pasa por alto).
func dropStrayEndifs(src string) string {
	lines := strings.Split(src, "\n")
	depth := 0
	for i, l := range lines {
		d := strings.TrimSpace(l)
		if !strings.HasPrefix(d, "#") {
			continue
		}
		d = strings.TrimSpace(d[1:])
		switch {
		case strings.HasPrefix(d, "if"):
			depth++
		case strings.HasPrefix(d, "endif"):
			if depth == 0 {
				lines[i] = ""
			} else {
				depth--
			}
		}
	}
	return strings.Join(lines, "\n")
}

// varyingTypes lee los «varying» de un shader de vértices armado.
func varyingTypes(src string) map[string]string {
	out := map[string]string{}
	toks := tokenizeGLSL(src)
	sig := significant(toks)
	for i := 0; i+2 < len(sig); i++ {
		if toks[sig[i]].text == "varying" {
			j := i + 1
			for j < len(sig) && isQualifier(toks[sig[j]].text) {
				j++
			}
			if j+1 < len(sig) {
				out[toks[sig[j+1]].text] = toks[sig[j]].text
			}
		}
	}
	return out
}

// ── Tokens ──────────────────────────────────────────────────────────────────

type glTok struct {
	text string
	kind byte // 'i' identificador, 'n' número, 'p' signo, ' ' espacio/comentario, '#' línea del preprocesador
}

func tokenizeGLSL(src string) []glTok {
	var toks []glTok
	lineStart := true
	for i := 0; i < len(src); {
		c := src[i]
		var end int
		var kind byte
		switch {
		case lineStart && strings.HasPrefix(strings.TrimLeft(src[i:], " \t"), "#"):
			end, kind = directiveEnd(src, i), '#'
		case c == '\n':
			end, kind = i+1, ' '
		case c == ' ' || c == '\t' || c == '\r':
			end, kind = spanEnd(src, i, func(b byte) bool { return b == ' ' || b == '\t' || b == '\r' }), ' '
		case strings.HasPrefix(src[i:], "//"):
			end, kind = lineEnd(src, i), ' '
		case strings.HasPrefix(src[i:], "/*"):
			end, kind = blockCommentEnd(src, i), ' '
		case isIdentStart(c):
			end, kind = spanEnd(src, i, func(b byte) bool { return isIdentStart(b) || isDigit(b) }), 'i'
		case isDigit(c) || c == '.' && i+1 < len(src) && isDigit(src[i+1]):
			end, kind = numberEnd(src, i), 'n'
		default:
			end, kind = i+operatorLen(src[i:]), 'p'
		}
		toks = append(toks, glTok{src[i:end], kind})
		// Una línea empieza tras un salto. Los espacios, los comentarios y las directivas no cuentan como su comienzo.
		switch {
		case c == '\n':
			lineStart = true
		case kind != ' ' && kind != '#':
			lineStart = false
		}
		i = end
	}
	return toks
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// spanEnd da dónde acaba la racha de caracteres que cumplen in, empezando en src[i].
func spanEnd(src string, i int, in func(byte) bool) int {
	for i < len(src) && in(src[i]) {
		i++
	}
	return i
}

// lineEnd da dónde acaba la línea que empieza en src[i] (sin el salto).
func lineEnd(src string, i int) int {
	if j := strings.IndexByte(src[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(src)
}

// directiveEnd da dónde acaba una directiva del preprocesador: al final de la línea, salvo que siga con «\».
func directiveEnd(src string, i int) int {
	for i < len(src) && src[i] != '\n' {
		if src[i] == '\\' && i+1 < len(src) && src[i+1] == '\n' {
			i += 2
			continue
		}
		i++
	}
	return i
}

// blockCommentEnd da dónde acaba un comentario «/* … */» (o el shader, si no se cierra).
func blockCommentEnd(src string, i int) int {
	if j := strings.Index(src[i+2:], "*/"); j >= 0 {
		return i + 2 + j + 2
	}
	return len(src)
}

// numberEnd da dónde acaba un número: dígitos, punto, sufijos («f», «u») y exponente («1e-3»).
func numberEnd(src string, i int) int {
	j := i
	for j < len(src) && (isDigit(src[j]) || src[j] == '.' || isIdentStart(src[j]) ||
		(src[j] == '-' || src[j] == '+') && (src[j-1] == 'e' || src[j-1] == 'E')) {
		j++
	}
	return j
}

// operatorLen es lo que ocupa el signo que empieza src: los operadores de dos o tres caracteres van juntos.
func operatorLen(src string) int {
	for _, op := range []string{"<<=", ">>=", "==", "!=", "<=", ">=", "&&", "||", "^^", "++", "--", "+=", "-=", "*=", "/=",
		"%=", "&=", "|=", "^=", "<<", ">>"} {
		if strings.HasPrefix(src, op) {
			return len(op)
		}
	}
	return 1
}

func isIdentStart(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isQualifier(s string) bool {
	switch s {
	case "const", "highp", "mediump", "lowp", "in", "out", "inout", "flat", "smooth", "noperspective", "centroid", "invariant":
		return true
	}
	return false
}

func joinTokens(toks []glTok) string {
	var b strings.Builder
	for _, t := range toks {
		b.WriteString(t.text)
	}
	return b.String()
}

// significant da las posiciones de los tokens que no son espacios, comentarios ni líneas del preprocesador.
func significant(toks []glTok) []int {
	var out []int
	for i, t := range toks {
		if t.kind != ' ' && t.kind != '#' {
			out = append(out, i)
		}
	}
	return out
}

// exprEnd da dónde acaba una expresión que empieza en sig[k]: en la primera «,», «;» o «)» de su nivel.
func exprEnd(toks []glTok, sig []int, k int) int {
	depth := 0
	for ; k < len(sig); k++ {
		switch toks[sig[k]].text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			if depth == 0 {
				return k
			}
			depth--
		case ",", ";":
			if depth == 0 {
				return k
			}
		}
	}
	return k
}

// wrap pone «tipo(» delante del token sig[a] y «)» delante del token sig[b] (la expresión va de a a b-1).
func wrap(toks []glTok, sig []int, a, b int, typ string) {
	toks[sig[a]].text = typ + "(" + toks[sig[a]].text
	last := sig[b-1]
	toks[last].text += ")"
}

// ── Declaraciones y asignaciones ────────────────────────────────────────────

// relaxDecls convierte al tipo de la variable lo que se le guarda: «int i = 2.0 * x» → «int i = int(2.0 * x)», y
// quita «const» de las variables locales que dependen de otras (HLSL las admite).
func relaxDecls(toks []glTok) []glTok {
	sig := significant(toks)
	uniforms := uniformNames(toks, sig)
	depth := 0
	for k := 0; k < len(sig); k++ {
		t := toks[sig[k]].text
		switch t {
		case "{":
			depth++
			continue
		case "}":
			depth--
			continue
		}
		if _, ok := valueTypes[t]; !ok || k+1 >= len(sig) || toks[sig[k+1]].kind != 'i' {
			continue
		}
		// ¿una llamada (vec3(…)) o un parámetro de función? Los parámetros no se tocan.
		prev := ""
		if k > 0 {
			prev = toks[sig[k-1]].text
		}
		if prev != "uniform" && prev != "varying" && prev != "attribute" {
			relaxDeclarators(toks, sig, k, prev == "const", depth == 0, uniforms)
		}
	}
	return toks
}

// uniformNames son los nombres de los uniforms del shader.
func uniformNames(toks []glTok, sig []int) map[string]bool {
	names := map[string]bool{}
	for k := 0; k+2 < len(sig); k++ {
		if toks[sig[k]].text == "uniform" {
			names[toks[sig[k+2]].text] = true
		}
	}
	return names
}

// relaxDeclarators recorre la declaración «TIPO nombre [= expr] {, nombre [= expr]} ;» cuyo tipo está en sig[k]: convierte
// al tipo lo que se guarda y arregla las «const» (en sig[k-1]) que HLSL admite y GLSL no.
func relaxDeclarators(toks []glTok, sig []int, k int, isConst, global bool, uniforms map[string]bool) {
	typ := toks[sig[k]].text
	for j := k + 1; j+1 < len(sig) && toks[sig[j]].kind == 'i'; {
		switch toks[sig[j+1]].text {
		case "[": // vectores con tamaño: no se tocan
			return
		case "=":
			a := j + 2
			b := exprEnd(toks, sig, a)
			dependent := usesAny(toks, sig, a, b, uniforms)
			if b > a && !alreadyCast(toks, sig, a, b, typ) {
				wrap(toks, sig, a, b, typ)
			}
			if isConst && !global {
				toks[sig[k-1]].text = "" // const local: puede depender de uniforms
			}
			if isConst && global && dependent && b < len(sig) && toks[sig[b]].text == ";" {
				constToMacro(toks, sig, k-1, a, b, toks[sig[j]].text)
				return
			}
			j = b
		default:
			j++
		}
		if j >= len(sig) || toks[sig[j]].text != "," {
			return
		}
		j++
	}
}

// constToMacro cambia la «const» global de sig[at] (GLSL no admite que dependa de uniforms) por una macro con el valor
// que va de sig[a] a sig[b].
func constToMacro(toks []glTok, sig []int, at, a, b int, name string) {
	var expr strings.Builder
	for x := sig[a]; x < sig[b] && toks[x].kind != '#'; x++ {
		expr.WriteString(strings.ReplaceAll(toks[x].text, "\n", " "))
		toks[x].text = ""
	}
	for x := sig[at]; x <= sig[b]; x++ {
		if toks[x].text == "\n" {
			toks[x].text = " " // los saltos de línea se quedan como espacios: no se pegan las palabras
			continue
		}
		toks[x].text = ""
	}
	toks[sig[at]].text = "\n#define " + name + " (" + strings.TrimSpace(expr.String()) + ")\n"
}

// scopes sigue qué variables hay declaradas en cada bloque { } mientras se recorre el shader.
type scopes struct {
	stack   []map[string]string
	pending map[string]string // parámetros y variables de un for(…): pasan al bloque que se abre después
	parens  int
}

func newScopes() *scopes {
	return &scopes{stack: []map[string]string{{}}, pending: map[string]string{}}
}

func (s *scopes) lookup(name string) string {
	for i := len(s.stack) - 1; i >= 0; i-- {
		if t, ok := s.stack[i][name]; ok {
			return t
		}
	}
	return ""
}

// step actualiza los ámbitos con el token sig[k] (antes de mirar si es una asignación).
func (s *scopes) step(toks []glTok, sig []int, k int) {
	t := toks[sig[k]].text
	// los paréntesis se cuentan dentro del texto: wrap puede haber añadido «tipo(» o «)» a tokens que aún no se vieron
	s.parens += strings.Count(t, "(") - strings.Count(t, ")")
	switch t {
	case "{":
		s.stack = append(s.stack, s.pending)
		s.pending = map[string]string{}
	case "}":
		if len(s.stack) > 1 {
			s.stack = s.stack[:len(s.stack)-1]
		}
	case ";":
		if s.parens == 0 {
			s.pending = map[string]string{}
		}
	}
	if valueTypes[t] == 0 || k+1 >= len(sig) || toks[sig[k+1]].kind != 'i' || (k > 0 && toks[sig[k-1]].text == ".") {
		return
	}
	if k+2 < len(sig) && toks[sig[k+2]].text == "(" { // una función
		return
	}
	into := s.stack[len(s.stack)-1]
	if s.parens > 0 {
		into = s.pending
	}
	for j := k + 1; j < len(sig) && toks[sig[j]].kind == 'i'; {
		into[toks[sig[j]].text] = t
		e := j + 1
		if e < len(sig) && toks[sig[e]].text == "[" {
			e = exprCloser(toks, sig, e) + 1
		}
		if e > 0 && e < len(sig) && toks[sig[e]].text == "=" {
			e = exprEnd(toks, sig, e+1)
		}
		if e <= 0 || e+1 >= len(sig) || toks[sig[e]].text != "," || s.parens > 0 {
			break
		}
		j = e + 1
	}
}

// relaxAssigns convierte al tipo de la variable lo que se le asigna después («x = expr;», «x += expr;», y «x *= expr;»
// si x es un número), y recorta los vectores más grandes que aparecen sueltos en lo que se guarda en un vec2 o vec3
// («vec2 uv = a * v4» → «a * vec2(v4)»), como hace HLSL.
func relaxAssigns(toks []glTok) []glTok {
	sig := significant(toks)
	sc := newScopes()
	for k := 0; k+1 < len(sig); k++ {
		sc.step(toks, sig, k)
		tk := toks[sig[k]]
		if tk.kind != 'i' {
			continue
		}
		typ := sc.lookup(tk.text)
		if typ == "" {
			continue
		}
		decl := false
		if k > 0 {
			p := toks[sig[k-1]].text
			if p == "." {
				continue
			}
			decl = valueTypes[p] > 0 || p == ","
		}
		op := toks[sig[k+1]].text
		scalar := valueTypes[typ] == 1
		switch {
		case op == "=" || op == "+=" || op == "-=":
		case (op == "*=" || op == "/=") && scalar && !decl:
		default:
			continue
		}
		a := k + 2
		b := exprEnd(toks, sig, a)
		if b <= a || b >= len(sig) {
			continue
		}
		if n := valueTypes[typ]; strings.HasPrefix(typ, "vec") && n < 4 {
			narrow(toks, sig, a, b, typ, n, sc)
		}
		if !decl && toks[sig[b]].text == ";" && !alreadyCast(toks, sig, a, b, typ) {
			wrap(toks, sig, a, b, typ)
		}
	}
	return toks
}

// narrow recorta a vecN las variables vecM (M > N) que aparecen sin «.xy» en la expresión sig[a:b], fuera de
// llamadas y paréntesis (dentro de ellos no se sabe qué tamaño hace falta).
func narrow(toks []glTok, sig []int, a, b int, typ string, n int, sc *scopes) {
	if alreadyCast(toks, sig, a, b, typ) {
		a, b = a+2, b-1
	}
	depth := 0
	for k := a; k < b; k++ {
		t := toks[sig[k]]
		switch t.text {
		case "(", "[":
			depth++
			continue
		case ")", "]":
			depth--
			continue
		}
		if depth != 0 || t.kind != 'i' {
			continue
		}
		if k > a && toks[sig[k-1]].text == "." {
			continue
		}
		if k+1 < b && (toks[sig[k+1]].text == "." || toks[sig[k+1]].text == "[" || toks[sig[k+1]].text == "(") {
			continue
		}
		if vt := sc.lookup(t.text); strings.HasPrefix(vt, "vec") && valueTypes[vt] > n {
			toks[sig[k]].text = typ + "(" + t.text + ")"
		}
	}
}

func usesAny(toks []glTok, sig []int, a, b int, names map[string]bool) bool {
	for k := a; k < b; k++ {
		if names[toks[sig[k]].text] {
			return true
		}
	}
	return false
}

func alreadyCast(toks []glTok, sig []int, a, b int, typ string) bool {
	if toks[sig[a]].text != typ || a+1 >= b || toks[sig[a+1]].text != "(" {
		return false
	}
	return exprEnd(toks, sig, a+2) == b-1 // tipo( … ) ocupa toda la expresión
}

// relaxCalls convierte los argumentos al tipo de los parámetros en las llamadas a funciones del propio shader
// (HLSL recorta un vec2 que llega a un float; GLSL no encuentra la función). Solo en funciones sin sobrecargas.
func relaxCalls(toks []glTok) []glTok {
	sig := significant(toks)
	type fn struct {
		params []string // tipo de cada parámetro ("" = no se toca: out, inout, structs, samplers…)
		multi  bool
	}
	funcs := map[string]*fn{}
	for k := 0; k+2 < len(sig); k++ {
		ret := toks[sig[k]].text
		if (valueTypes[ret] == 0 && ret != "void" && !strings.HasPrefix(ret, "mat")) || toks[sig[k+1]].kind != 'i' || toks[sig[k+2]].text != "(" {
			continue
		}
		if k > 0 && (toks[sig[k-1]].text == "=" || toks[sig[k-1]].text == "(" || toks[sig[k-1]].text == ",") {
			continue
		}
		name := toks[sig[k+1]].text
		end := exprCloser(toks, sig, k+2)
		if end < 0 {
			continue
		}
		var params []string
		cur := []string{}
		flush := func() {
			typ := ""
			out := false
			for _, w := range cur {
				if w == "out" || w == "inout" {
					out = true
				}
				if valueTypes[w] > 0 {
					typ = w
				}
			}
			if out || strings.Contains(strings.Join(cur, " "), "[") {
				typ = ""
			}
			if len(cur) > 0 && !(len(cur) == 1 && cur[0] == "void") {
				params = append(params, typ)
			}
			cur = cur[:0]
		}
		for x := k + 3; x < end; x++ {
			if toks[sig[x]].text == "," {
				flush()
			} else {
				cur = append(cur, toks[sig[x]].text)
			}
		}
		flush()
		if f, ok := funcs[name]; ok {
			if strings.Join(f.params, ",") != strings.Join(params, ",") {
				f.multi = true
			}
			continue
		}
		funcs[name] = &fn{params: params}
	}
	for k := 0; k+1 < len(sig); k++ {
		f := funcs[toks[sig[k]].text]
		if f == nil || f.multi || toks[sig[k+1]].text != "(" {
			continue
		}
		if k > 0 && (valueTypes[toks[sig[k-1]].text] > 0 || toks[sig[k-1]].text == "void" || strings.HasPrefix(toks[sig[k-1]].text, "mat")) {
			continue // la definición
		}
		a := k + 2
		for i := 0; i < len(f.params); i++ {
			b := exprEnd(toks, sig, a)
			if b <= a || b >= len(sig) {
				break
			}
			if t := f.params[i]; t != "" && !alreadyCast(toks, sig, a, b, t) {
				wrap(toks, sig, a, b, t)
			}
			if toks[sig[b]].text != "," {
				break
			}
			a = b + 1
		}
	}
	return toks
}

// relaxReturns convierte lo que devuelve una función a su tipo («return vec3(…)» en una función float se queda con x).
func relaxReturns(toks []glTok) []glTok {
	sig := significant(toks)
	ret, depth := "", 0
	for k := 0; k < len(sig); k++ {
		t := toks[sig[k]].text
		switch {
		case t == "{":
			depth++
		case t == "}":
			if depth--; depth == 0 {
				ret = ""
			}
		case depth == 0 && k+2 < len(sig) && toks[sig[k+1]].kind == 'i' && toks[sig[k+2]].text == "(":
			ret = ""
			if valueTypes[t] > 0 {
				ret = t
			}
		case t == "return" && ret != "" && depth > 0:
			a := k + 1
			b := exprEnd(toks, sig, a)
			if b > a && b < len(sig) && toks[sig[b]].text == ";" && !alreadyCast(toks, sig, a, b, ret) {
				wrap(toks, sig, a, b, ret)
			}
		}
	}
	return toks
}

// relaxIndexes pasa a int los índices de los vectores («a[i * 2.0]»).
func relaxIndexes(toks []glTok) []glTok {
	sig := significant(toks)
	for k := 1; k < len(sig); k++ {
		if toks[sig[k]].text != "[" {
			continue
		}
		p := toks[sig[k-1]]
		if p.kind != 'i' && p.text != "]" && p.text != ")" || valueTypes[p.text] > 0 {
			continue
		}
		// declaraciones («float a[3]»): el tamaño se deja
		if k >= 2 && (valueTypes[toks[sig[k-2]].text] > 0 || strings.HasPrefix(toks[sig[k-2]].text, "mat")) {
			continue
		}
		e := exprCloser(toks, sig, k)
		if e > k+1 && !alreadyCast(toks, sig, k+1, e, "int") {
			wrap(toks, sig, k+1, e, "int")
		}
	}
	return toks
}

// ── «%» con decimales ───────────────────────────────────────────────────────

// relaxMod cambia «a % b» por «nw_mod(a, b)» (con decimales, como fmod de HLSL; con enteros, igual que antes).
func relaxMod(toks []glTok) []glTok {
	for {
		sig := significant(toks)
		k := -1
		for i, s := range sig {
			if toks[s].text == "%" {
				k = i
				break
			}
		}
		if k <= 0 || k+1 >= len(sig) {
			return toks
		}
		a := operandStart(toks, sig, k-1)
		b := operandEnd(toks, sig, k+1)
		if a < 0 || b < 0 {
			toks[sig[k]].text = "/*%*/-" // no se entiende: mejor un error claro que un bucle sin fin
			return toks
		}
		toks[sig[a]].text = "nw_mod(" + toks[sig[a]].text
		toks[sig[k]].text = ","
		toks[sig[b]].text += ")"
		toks = tokenizeGLSL(joinTokens(toks))
	}
}

// operandStart da dónde empieza el operando que acaba en sig[k] (nombre, número, llamada, paréntesis, .x, [i]…).
func operandStart(toks []glTok, sig []int, k int) int {
	for k >= 0 {
		t := toks[sig[k]]
		switch {
		case t.text == ")" || t.text == "]":
			open := map[string]string{")": "(", "]": "["}[t.text]
			if k = matchingOpen(toks, sig, k, open); k < 0 {
				return -1
			}
			switch {
			case open == "(" && k > 0 && toks[sig[k-1]].kind == 'i': // llamada: f( … )
				k--
			case open == "[" && k > 0: // índice: a[ … ]
				k--
				continue
			}
		case t.kind == 'i' || t.kind == 'n':
		default:
			return -1
		}
		if k > 0 && toks[sig[k-1]].text == "." {
			k -= 2
			continue
		}
		return k
	}
	return -1
}

// matchingOpen da dónde está el «(» o «[» (open) que abre lo que cierra sig[k], o -1.
func matchingOpen(toks []glTok, sig []int, k int, open string) int {
	closer := toks[sig[k]].text
	depth := 0
	for ; k >= 0; k-- {
		switch toks[sig[k]].text {
		case closer:
			depth++
		case open:
			depth--
		}
		if depth == 0 {
			return k
		}
	}
	return -1
}

// operandEnd da dónde acaba el operando que empieza en sig[k].
func operandEnd(toks []glTok, sig []int, k int) int {
	if k < len(sig) && (toks[sig[k]].text == "-" || toks[sig[k]].text == "+") {
		k++
	}
	if k >= len(sig) {
		return -1
	}
	switch t := toks[sig[k]]; {
	case t.text == "(":
		k = exprCloser(toks, sig, k)
	case (t.kind == 'i' || t.kind == 'n') && k+1 < len(sig) && toks[sig[k+1]].text == "(":
		k = exprCloser(toks, sig, k+1) // llamada a función
	case t.kind == 'i' || t.kind == 'n':
	default:
		return -1
	}
	// .x, [i]
	for k >= 0 && k+1 < len(sig) {
		switch n := toks[sig[k+1]].text; {
		case n == "." && k+2 < len(sig):
			k += 2
		case n == "[":
			k = exprCloser(toks, sig, k+1)
		default:
			return k
		}
	}
	return k
}

// swizzleUse da cuántas componentes hacen falta para los «.xyzw» que se leen de una variable (0 si ninguno).
func swizzleUse(toks []glTok, sig []int, name string) int {
	need := 0
	for k := 0; k+2 < len(sig); k++ {
		if toks[sig[k]].text != name || toks[sig[k+1]].text != "." {
			continue
		}
		for _, c := range toks[sig[k+2]].text {
			i := strings.IndexRune("xyzw", c)
			if i < 0 {
				i = strings.IndexRune("rgba", c)
			}
			if i < 0 {
				i = strings.IndexRune("stpq", c)
			}
			need = max(need, i+1)
		}
	}
	return need
}

func exprCloser(toks []glTok, sig []int, k int) int {
	open := toks[sig[k]].text
	closer := map[string]string{"(": ")", "[": "]"}[open]
	depth := 0
	for ; k < len(sig); k++ {
		switch toks[sig[k]].text {
		case open:
			depth++
		case closer:
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return -1
}

// ── Varyings del shader de píxeles ──────────────────────────────────────────

// relaxVaryings copia los «varying» a variables normales al empezar main(): así se pueden escribir (HLSL lo permite)
// y se adaptan al tamaño que manda el shader de vértices (vec4 → vec2 se queda con las dos primeras). El varying
// conserva su nombre (así se enlaza con el de vértices) y un #define lleva los usos a la copia.
func relaxVaryings(toks []glTok, from map[string]string) []glTok {
	// profundidad de #if de cada token (los varying condicionales no se tocan)
	cond := make([]int, len(toks))
	depth := 0
	for i, t := range toks {
		if t.kind == '#' {
			d := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t.text), "#"))
			switch {
			case strings.HasPrefix(d, "if"):
				depth++
			case strings.HasPrefix(d, "endif"):
				depth--
			}
		}
		cond[i] = depth
	}
	sig := significant(toks)
	var copies []string
	for k := 0; k+3 < len(sig); k++ {
		if toks[sig[k]].text != "varying" || cond[sig[k]] != 0 {
			continue
		}
		j := k + 1
		for j < len(sig) && isQualifier(toks[sig[j]].text) {
			j++
		}
		if j+2 >= len(sig) || toks[sig[j+2]].text != ";" {
			continue
		}
		typ, name := toks[sig[j]].text, toks[sig[j+1]].text
		n := valueTypes[typ]
		if n == 0 {
			continue
		}
		src := typ
		if t, ok := from[name]; ok && valueTypes[t] > 0 {
			src = t
		}
		// si el shader lee componentes que su tipo no tiene (vec2 con .zw) y el de vértices sí los manda, la copia
		// toma el tipo del de vértices
		if m := valueTypes[src]; m > n && swizzleUse(toks, sig, name) > n && strings.HasPrefix(src, "vec") {
			typ, n = src, m
		}
		value := name
		if m := valueTypes[src]; m < n { // el de vértices manda menos componentes: se completan con ceros
			value += strings.Repeat(", 0.0", n-m)
		}
		toks[sig[k]].text = fmt.Sprintf("varying %[1]s %[2]s;\n%[3]s nw_v_%[2]s;\n%[3]s nw_read_%[2]s() { return %[3]s(%[4]s); }\n#define %[2]s nw_v_%[2]s\n",
			src, name, typ, value)
		for x := k + 1; x <= j+2; x++ {
			toks[sig[x]].text = ""
		}
		copies = append(copies, fmt.Sprintf("nw_v_%[1]s = nw_read_%[1]s();", name))
	}
	if len(copies) == 0 {
		return toks
	}
	for k := 0; k+3 < len(sig); k++ {
		if toks[sig[k]].text == "void" && toks[sig[k+1]].text == "main" && toks[sig[k+2]].text == "(" {
			e := exprCloser(toks, sig, k+2)
			for e >= 0 && e < len(sig) && toks[sig[e]].text != "{" {
				e++
			}
			if e >= 0 && e < len(sig) {
				toks[sig[e]].text = "{ " + strings.Join(copies, " ")
			}
			break
		}
	}
	return toks
}
