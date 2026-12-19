package engine

import (
	_ "embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

//go:embed shaders/vertexShader.glsl
var vertexShaderSource string

//go:embed shaders/fragmentShader.glsl
var fragmentShaderSource string

//go:embed shaders/postprocessFragment.glsl
var ppFragmentShaderSource string

//go:embed shaders/postprocessVertex.glsl
var ppVertexShaderSource string

//go:embed shaders/uiFragment.glsl
var uiFragmentSource string

type Shader struct{ *program }

type program struct {
	cleanup  *gpuCleanupEntry
	id       uint32
	uniforms map[string]int32
}

var shaderMap map[string]Shader

// Deprecated: Use [Assets.LoadShader] instead. LoadShader panics on error.
func LoadShader(vertex, fragment, name string) {
	shader := NewShaderFromFile(vertex, fragment)
	registerShader(name, shader)
}

// Replacing a named program also switches the active post pass.
func registerShader(name string, next Shader) {
	old := shaderMap[name]
	shaderMap[name] = next
	if old.program == nil || old == next {
		return
	}
	if r, ok := Renderer.(*renderer); ok && r.postShader == old {
		r.postShader = next
	}
	watchedShaders = slices.DeleteFunc(watchedShaders, func(w shaderFiles) bool { return w.shader == old })
	old.cleanup.release()
}

func shaderLog(id uint32, size int32, read func(uint32, int32, *int32, *uint8)) string {
	if size <= 0 {
		return "no driver log"
	}
	buf := make([]byte, size)
	var n int32
	read(id, size, &n, &buf[0])
	return string(buf[:n])
}

func linkProgram(vertex, fragment string) (uint32, error) {
	vShader, err := compileShader(vertex, gl.VERTEX_SHADER)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(vShader)
	fShader, err := compileShader(fragment, gl.FRAGMENT_SHADER)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(fShader)
	// Create program and bind shaders
	id := gl.CreateProgram()

	gl.AttachShader(id, vShader)
	gl.AttachShader(id, fShader)
	gl.LinkProgram(id)

	// Log errors
	var status int32
	gl.GetProgramiv(id, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetProgramiv(id, gl.INFO_LOG_LENGTH, &logLength)
		log := shaderLog(id, logLength, gl.GetProgramInfoLog)
		gl.DeleteProgram(id)
		return 0, fmt.Errorf("shader linking error: %v", log)
	}

	return id, nil
}

// NewShaderFromString compiles and links GLSL source strings. Panics on error.
// Prefer [Assets.LoadShader] for loading post-processing shaders.
func NewShaderFromString(vertexSrc, fragmentSrc string) Shader {
	id, err := linkProgram(vertexSrc, fragmentSrc)
	if err != nil {
		panic(err)
	}
	s := Shader{&program{id: id, uniforms: make(map[string]int32)}}
	s.cleanup = trackGPUCleanup(func() { gl.DeleteProgram(s.id) })
	return s
}

type shaderFiles struct {
	shader                   Shader
	vertex, fragment         string
	lastVertex, lastFragment string
	lastError                string
}

var watchedShaders []shaderFiles

// Deprecated: Use [Assets.LoadShader] instead. NewShaderFromFile panics on error.
func NewShaderFromFile(vertexPath, fragmentPath string) Shader {
	return loadShaderFiles(vertexPath, fragmentPath, os.ReadFile)
}

// LoadShader registers a shader globally until replacement or GPU shutdown, even after Assets.Unload. WatchShaders still polls disk for edits.
func (a *Assets) LoadShader(vertex, fragment, name string) {
	registerShader(name, loadShaderFiles(vertex, fragment, func(path string) ([]byte, error) { return fs.ReadFile(a.files, path) }))
}

func loadShaderFiles(vertexPath, fragmentPath string, read func(string) ([]byte, error)) Shader {
	files := shaderFiles{vertex: vertexPath, fragment: fragmentPath}
	v, f, err := files.read(read)
	if err != nil {
		panic(err)
	}
	files.shader = NewShaderFromString(v, f)
	files.lastVertex, files.lastFragment = v, f
	watchedShaders = append(watchedShaders, files)
	return files.shader
}

func (w *shaderFiles) read(readFile func(string) ([]byte, error)) (string, string, error) {
	v, err := readFile(w.vertex)
	if err != nil {
		return "", "", err
	}
	f, err := readFile(w.fragment)
	return string(v), string(f), err
}

// WatchShaders enables live editing from the repository root.
func (g *Game) WatchShaders() {
	g.watchShaders = true
}

func reloadShaders() {
	for i := range watchedShaders {
		w := &watchedShaders[i]
		v, f, err := w.read(os.ReadFile)
		if err != nil {
			if w.lastError != err.Error() {
				log.Print(err)
				w.lastError = err.Error()
			}
			continue
		}
		w.lastError = ""
		if v == w.lastVertex && f == w.lastFragment {
			continue
		}
		w.lastVertex, w.lastFragment = v, f
		id, err := linkProgram(v, f)
		if err != nil {
			log.Printf("Keeping previous shader (%s, %s): %v", w.vertex, w.fragment, err)
			continue
		}
		old := w.shader.id
		w.shader.id = id
		clear(w.shader.uniforms)
		gl.DeleteProgram(old)
		log.Printf("Reloaded %s and %s", w.vertex, w.fragment)
	}
}

func (s Shader) Use() {
	gl.UseProgram(s.id)
}

func (s Shader) SetBool(name string, value bool) {
	var v int32 = gl.TRUE
	if !value {
		v = gl.FALSE
	}
	gl.Uniform1i(s.UniformLoc(name), v)
}

func (s Shader) SetInt(name string, v int32) {
	gl.Uniform1i(s.UniformLoc(name), v)
}

func (s Shader) SetFloat(name string, v float32) {
	gl.Uniform1f(s.UniformLoc(name), v)
}

func uniformCount(count int32, components int, v []float32) int32 {
	if count < 0 || int(count) > len(v)/components {
		panic("engine: invalid uniform array count")
	}
	return count
}

func (s Shader) SetFloatArray(name string, i int32, v []float32) {
	if uniformCount(i, 1, v) > 0 {
		gl.Uniform1fv(s.UniformLoc(name), i, &v[0])
	}
}

func (s Shader) SetVec2(name string, v mgl32.Vec2) {
	gl.Uniform2f(s.UniformLoc(name), v[0], v[1])
}

func (s Shader) SetVec2Array(name string, i int32, v []float32) {
	if uniformCount(i, 2, v) > 0 {
		gl.Uniform2fv(s.UniformLoc(name), i, &v[0])
	}
}

func (s Shader) SetVec3(name string, v mgl32.Vec3) {
	gl.Uniform3f(s.UniformLoc(name), v[0], v[1], v[2])
}

func (s Shader) SetVec3Array(name string, i int32, v []float32) {
	if uniformCount(i, 3, v) > 0 {
		gl.Uniform3fv(s.UniformLoc(name), i, &v[0])
	}
}

func (s Shader) SetVec4(name string, v mgl32.Vec4) {
	gl.Uniform4f(s.UniformLoc(name), v[0], v[1], v[2], v[3])
}

func (s Shader) SetVec4Array(name string, i int32, v []float32) {
	if uniformCount(i, 4, v) > 0 {
		gl.Uniform4fv(s.UniformLoc(name), i, &v[0])
	}
}

func (s Shader) SetMatrix(name string, value mgl32.Mat4) {
	mat := [16]float32(value)
	gl.UniformMatrix4fv(s.UniformLoc(name), 1, false, &mat[0])
}

func (s Shader) UniformLoc(name string) int32 {
	loc, ok := s.uniforms[name]
	if !ok {
		loc = gl.GetUniformLocation(s.id, gl.Str(name+"\x00"))
		s.uniforms[name] = loc
	}
	return loc
}

func compileShader(src string, shaderType uint32) (uint32, error) {
	if len(src) == 0 {
		return 0, fmt.Errorf("empty shader source")
	}
	if src[len(src)-1] != '\x00' {
		src += string('\x00')
	}
	shader := gl.CreateShader(shaderType)
	csources, free := gl.Strs(src)
	gl.ShaderSource(shader, 1, csources, nil)
	free()
	gl.CompileShader(shader)

	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &logLength)
		log := shaderLog(shader, logLength, gl.GetShaderInfoLog)
		gl.DeleteShader(shader)
		return 0, fmt.Errorf("shader compilation failed: %v", log)
	}
	return shader, nil
}
