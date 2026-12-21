package engine

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

const MAX_LIGHTS = 15

type renderer struct {
	renderBuffer       []renderItem
	spriteMesh         *mesh
	batchVertices      []float32
	batchIndices       []uint32
	uiBuffer           []renderItem
	uiVertices         []float32
	uiIndices          []uint32
	lastUIRect         bool
	uiMesh             *mesh
	ambientLight       mgl32.Vec3
	activeCam          Camera
	bounds             viewport
	disableCulling     bool
	projection         mgl32.Mat4
	exposure           float32
	postShader         Shader
	positions, colours [MAX_LIGHTS * 4]float32
	falloffs           [MAX_LIGHTS * 3]float32
	lights             []Light
	droppedLights      int
	postFB             frameBuffer
	bloom              bloomPass
}

type renderItem struct {
	effects              mgl32.Vec2
	emission             Image
	strength             float32
	model                mgl32.Mat4
	sprite               bool
	width, height, sortY float32
	uv                   mgl32.Vec4
	// UI geometry is streamed through a single reusable mesh.
	reusable   bool
	vertices   []float32
	elements   []uint32
	vao        uint32
	indices    int32
	shader     Shader
	image      Image
	useNormals bool
	normals    Image
	transform  Transform
	colour     mgl32.Vec4
}

// Renderer2D collects world and UI submissions for a single draw.
type Renderer2D interface {
	// BeginScene clears previous submissions and sets the camera, RGB ambient
	// light and post-processing exposure.
	BeginScene(camera Camera, ambientLight mgl32.Vec3, exposure float32)
	// PushItem submits a Sprite or *Tilemap.
	PushItem(renderable)
	// PushLight adds a point light, subject to camera culling and MAX_LIGHTS.
	PushLight(Light)
	// DroppedLights counts visible submissions beyond the first MAX_LIGHTS
	// since BeginScene. Read it after submitting lights, e.g. in OnHUD.
	DroppedLights() int
	PushUI(renderItem)
	// SetBloom sets the emission blur radius in logical pixels (maximum 32)
	// and additive intensity for this frame after BeginScene. Zero disables it.
	SetBloom(radius, intensity float32)
	SetPostShader(string)
	render(display displayRect) (calls int)
	beginUI()
	pushRect(x, y, w, h float32, colour mgl32.Vec4)
}

type renderable interface {
	appendItems([]renderItem, viewport) []renderItem
}

var screenVAO uint32
var screenInd int32

var objectShader defaultShader
var uiShader defaultShader
var postShader postprocessShader

type defaultShader struct {
	Shader
}

func (ds defaultShader) loadUniforms(model, view, projection mgl32.Mat4) {
	ds.SetMatrix("u_projection", projection)
	ds.SetMatrix("u_view", view)
	ds.SetMatrix("u_model", model)
}

type postprocessShader struct {
	Shader
}

// Initialises a 2D renderer. Takes in the width and height of the window render target
func initRenderer2D(width, height float32) Renderer2D {
	watchedShaders = nil
	shaderMap = make(map[string]Shader)
	objectShader = defaultShader{NewShaderFromString(vertexShaderSource, fragmentShaderSource)}
	uiShader = defaultShader{NewShaderFromString(vertexShaderSource, uiFragmentSource)}
	postShader = postprocessShader{NewShaderFromString(ppVertexShaderSource, ppFragmentShaderSource)}

	watchedShaders = []shaderFiles{
		{shader: objectShader.Shader, vertex: "engine/shaders/vertexShader.glsl", fragment: "engine/shaders/fragmentShader.glsl", lastVertex: vertexShaderSource, lastFragment: fragmentShaderSource},
		{shader: uiShader.Shader, vertex: "engine/shaders/vertexShader.glsl", fragment: "engine/shaders/uiFragment.glsl", lastVertex: vertexShaderSource, lastFragment: uiFragmentSource},
		{shader: postShader.Shader, vertex: "engine/shaders/postprocessVertex.glsl", fragment: "engine/shaders/postprocessFragment.glsl", lastVertex: ppVertexShaderSource, lastFragment: ppFragmentShaderSource},
	}
	screenVAO, _, screenInd = screenQuadVAO()

	fb := newFrameBuffer(int32(width), int32(height))

	orthoProjection := mgl32.Ortho(0, width, height, 0, -0.1, 10.1)
	return &renderer{
		spriteMesh:   newMesh(),
		uiBuffer:     []renderItem{},
		lights:       []Light{},
		projection:   orthoProjection,
		activeCam:    Camera2D{},
		postShader:   postShader.Shader,
		postFB:       fb,
		uiMesh:       newMesh(),
		ambientLight: mgl32.Vec3{1, 1, 1},
	}
}

func (r *renderer) pushLightUniforms() {
	for i, l := range r.lights {
		copy(r.positions[4*i:], l.position[:])
		r.positions[4*i+3] = l.radius
		copy(r.colours[4*i:], l.Colour[:])
		copy(r.falloffs[3*i:], l.Falloffs[:])
	}
	n := int32(len(r.lights))
	objectShader.SetInt("lightCount", n)
	objectShader.SetVec4Array("lightPos", n, r.positions[:])
	objectShader.SetVec4Array("lightColour", n, r.colours[:])
	objectShader.SetVec3Array("falloff", n, r.falloffs[:])
}

func (r *renderer) BeginScene(c Camera, ambientLight mgl32.Vec3, exposure float32) {
	r.renderBuffer = r.renderBuffer[:0]
	r.lights = r.lights[:0]
	r.droppedLights = 0
	r.beginUI()
	if cam, ok := c.(*Camera2D); c == nil || ok && cam == nil {
		panic("engine: BeginScene requires a camera")
	}
	r.activeCam = c
	r.bounds = cameraBounds(c)
	if r.disableCulling {
		r.bounds = viewport{}
	}
	r.ambientLight = ambientLight
	r.SetBloom(16, 0.8)

	objectShader.Use()
	objectShader.SetInt("u_emission", 0)
	objectShader.SetInt("u_texture", 0) //GL_TEXTURE0
	objectShader.SetInt("u_normals", 0)
	objectShader.SetVec4("ambientLight", r.ambientLight.Vec4(1))

	r.exposure = exposure
}

func (r *renderer) beginUI() {
	r.uiBuffer = r.uiBuffer[:0]
	r.uiVertices = r.uiVertices[:0]
	r.uiIndices = r.uiIndices[:0]
}

func (r *renderer) PushItem(renderable renderable) {
	r.renderBuffer = renderable.appendItems(r.renderBuffer, r.bounds)
}

func (r *renderer) DroppedLights() int { return r.droppedLights }

func (r *renderer) PushLight(light Light) {
	if !r.bounds.seesLight(light) {
		return
	}
	if len(r.lights) >= MAX_LIGHTS {
		r.droppedLights++
		return
	}
	r.lights = append(r.lights, light)
}

func (r *renderer) PushUI(ri renderItem) {
	// Debug and particle batches can be redrawn before the frame is flushed.
	if ri.reusable {
		startV, startI := len(r.uiVertices), len(r.uiIndices)
		r.uiVertices = append(r.uiVertices, ri.vertices...)
		r.uiIndices = append(r.uiIndices, ri.elements...)
		ri.vertices = r.uiVertices[startV:]
		ri.elements = r.uiIndices[startI:]
	}
	r.lastUIRect = false
	r.uiBuffer = append(r.uiBuffer, ri)
}

// Batch adjacent rectangles of one colour without changing UI paint order.
// Only append to our own geometry. Other submissions may reuse their slices.
func (r *renderer) pushRect(x, y, w, h float32, colour mgl32.Vec4) {
	n := len(r.uiBuffer)
	if n == 0 || !r.lastUIRect || r.uiBuffer[n-1].colour != colour {
		r.PushUI(renderItem{transform: NewTransform(0, 0, 8), colour: colour})
		r.lastUIRect = true
	}
	appendRect(&r.uiBuffer[len(r.uiBuffer)-1], x, y, w, h)
}

func (r *renderer) SetPostShader(name string) {
	shader, ok := shaderMap[name]
	if !ok {
		r.postShader = postShader.Shader
		return
	}
	r.postShader = shader
}

func worldOrder(a, b renderItem) int {
	if order := cmp.Compare(a.transform.Pos[2], b.transform.Pos[2]); order != 0 {
		return order
	}
	return cmp.Compare(a.sortY, b.sortY)
}

func (item renderItem) mirroredNormal() bool {
	return item.useNormals && item.uv[0] > item.uv[1]
}

// Only merge adjacent sprites so transparent overlaps retain painter order.
func (r *renderer) drawSprites(items []renderItem) int {
	first := items[0]
	vertices, indices := r.batchVertices[:0], r.batchIndices[:0]
	count := 0
	for _, item := range items {
		if !item.sprite || item.mirroredNormal() != first.mirroredNormal() || item.image != first.image || item.useNormals != first.useNormals || item.normals != first.normals || item.emission != first.emission || item.strength != first.strength || item.effects != first.effects {
			break
		}
		model := item.model
		corners, faces := quad(item.width, item.height, item.uv)
		base := uint32(len(vertices) / 5)
		for i := 0; i < len(corners); i += 5 {
			world := model.Mul4x1(mgl32.Vec4{corners[i], corners[i+1], 0, 1})
			// Z is a logical layer. Keep all sprites inside the camera clip planes.
			vertices = append(vertices, world[0], world[1], 0, corners[i+3], corners[i+4])
		}
		for _, index := range faces {
			indices = append(indices, base+index)
		}
		count++
	}
	r.batchVertices, r.batchIndices = vertices, indices
	r.spriteMesh.upload(vertices, indices, gl.STREAM_DRAW)
	gl.DrawElements(gl.TRIANGLES, int32(len(indices)), gl.UNSIGNED_INT, nil)
	return count
}

func (r *renderer) render(display displayRect) (calls int) {
	// Bind scene framebuffer, render to texture
	r.postFB.use()
	bloom := r.bloom.prepare(r.postFB, r.renderBuffer)
	gl.Disable(gl.DEPTH_TEST)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.ClearColor(0, 0, 0, 0)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

	objectShader.Use()
	r.pushLightUniforms()
	view := r.activeCam.ViewMatrix()
	slices.SortStableFunc(r.renderBuffer, worldOrder)
	for items := r.renderBuffer; len(items) > 0; {
		item := items[0]
		gl.ActiveTexture(gl.TEXTURE0)
		item.image.Use()
		objectShader.SetFloat("emissionStrength", item.strength)
		objectShader.SetVec2("spriteEffects", item.effects)
		if item.strength > 0 {
			objectShader.SetInt("u_emission", 2)
			gl.ActiveTexture(gl.TEXTURE2)
			item.emission.Use()
			gl.ActiveTexture(gl.TEXTURE0)
		}
		objectShader.SetBool("useNormals", item.useNormals)
		if item.useNormals {
			objectShader.SetInt("u_normals", 1)
			objectShader.SetBool("mirrorNormal", item.mirroredNormal())
			gl.ActiveTexture(gl.TEXTURE1)
			item.normals.Use()
			gl.ActiveTexture(gl.TEXTURE0)
		}
		calls++
		if item.sprite {
			objectShader.loadUniforms(mgl32.Ident4(), view, r.projection)
			n := r.drawSprites(items)
			items = items[n:]
		} else {
			// Z is only a logical sort layer; keep geometry in the camera clip range.
			model := item.transform
			model.Pos[2] = 0
			objectShader.loadUniforms(GetMatrix(model), view, r.projection)
			gl.BindVertexArray(item.vao)
			gl.DrawElements(gl.TRIANGLES, item.indices, gl.UNSIGNED_INT, nil)
			items = items[1:]
		}
	}

	if bloom {
		r.bloom.apply(r.postFB)
		calls += 2
	}

	// now bind back to default framebuffer and draw a quad plane with the attached framebuffer color texture
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	gl.Disable(gl.DEPTH_TEST) // disable depth test so screen-space quad isn't discarded due to depth test.
	gl.Disable(gl.BLEND)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	// OpenGL measures the viewport from the bottom left. Clip overflowing
	// HUD geometry to the same rectangle, leaving the cleared bars black.
	x, y := int32(display.left), int32(display.fbHeight-display.top-display.height)
	w, h := int32(display.width), int32(display.height)
	gl.Viewport(x, y, w, h)
	if display.width != display.fbWidth || display.height != display.fbHeight {
		gl.Enable(gl.SCISSOR_TEST)
		gl.Scissor(x, y, w, h)
		defer gl.Disable(gl.SCISSOR_TEST)
	}

	gl.ActiveTexture(gl.TEXTURE0)
	r.postShader.Use()
	r.postShader.SetFloat("exposure", r.exposure)
	r.postShader.SetInt("u_texture", 0) //GL_TEXTURE0
	r.postFB.tex.image.Use()
	gl.BindVertexArray(screenVAO)
	calls++
	gl.DrawElements(gl.TRIANGLES, screenInd, gl.UNSIGNED_INT, nil)

	// Render UI on top
	// Create UI batch

	gl.Clear(gl.DEPTH_BUFFER_BIT)
	gl.Enable(gl.BLEND)
	uiShader.Use()
	gl.ActiveTexture(gl.TEXTURE0)
	for _, v := range r.uiBuffer {
		if len(v.elements) == 0 {
			continue
		}
		r.uiMesh.upload(v.vertices, v.elements, gl.STREAM_DRAW)
		// Solid rectangles ignore their sampler. Keep a complete texture bound.
		if v.image.gpuID() != 0 {
			v.image.Use()
		}
		uiShader.loadUniforms(GetMatrix(v.transform), mgl32.Translate3D(0, 0, -10), r.projection)
		uiShader.SetBool("u_solid", v.image.gpuID() == 0)
		uiShader.SetVec4("u_colour", v.colour)
		calls++
		gl.DrawElements(gl.TRIANGLES, int32(len(v.elements)), gl.UNSIGNED_INT, nil)
	}
	return calls
}

type frameBuffer struct {
	id  uint32
	rbo uint32

	tex    Texture
	width  int32
	height int32
}

func checkFramebuffer() {
	if status := gl.CheckFramebufferStatus(gl.FRAMEBUFFER); status != gl.FRAMEBUFFER_COMPLETE {
		panic(fmt.Sprintf("engine: incomplete framebuffer %#x", status))
	}
}

func newFrameBuffer(w, h int32) frameBuffer {
	var fbo uint32
	gl.GenFramebuffers(1, &fbo)
	trackGPUCleanup(func() { gl.DeleteFramebuffers(1, &fbo) })
	gl.BindFramebuffer(gl.FRAMEBUFFER, fbo)

	tex := newBlankTexture(float32(w), float32(h))

	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex.image.gpuID(), 0)

	var rbo uint32
	gl.GenRenderbuffers(1, &rbo)
	trackGPUCleanup(func() { gl.DeleteRenderbuffers(1, &rbo) })
	gl.BindRenderbuffer(gl.RENDERBUFFER, rbo)

	gl.RenderbufferStorage(gl.RENDERBUFFER, gl.DEPTH24_STENCIL8, w, h)
	gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.DEPTH_STENCIL_ATTACHMENT, gl.RENDERBUFFER, rbo)

	checkFramebuffer()
	// put the default buffer back
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)

	return frameBuffer{
		id:     fbo,
		rbo:    rbo,
		tex:    tex,
		width:  w,
		height: h,
	}
}

func (f frameBuffer) use() {
	gl.BindFramebuffer(gl.FRAMEBUFFER, f.id)
	gl.Viewport(0, 0, f.width, f.height)
}

func screenQuadVAO() (uint32, uint32, int32) {
	p, i := []float32{ // vertices
		-1, -1, 0.0, 0, 0,
		1, -1, 0.0, 1, 0,
		1, 1, 0.0, 1, 1,
		-1, 1, 0.0, 0, 1,
	}, []uint32{ // indices
		0, 1, 3,
		1, 2, 3,
	}
	return genVAO(p, i)
}

func quad(width, height float32, uv mgl32.Vec4) ([]float32, []uint32) {
	w2, h2 := width/2, height/2
	return []float32{ // vertices
			-w2, -h2, 0.0, uv[0], uv[2],
			w2, -h2, 0.0, uv[1], uv[2],
			w2, h2, 0.0, uv[1], uv[3],
			-w2, h2, 0.0, uv[0], uv[3],
		}, []uint32{ // indices
			0, 1, 3,
			1, 2, 3,
		}
}

// returns vao, vbo, indices
func genVAO(p []float32, i []uint32) (uint32, uint32, int32) {
	m, indices := genMesh(p, i)
	return m.vao, m.vbo, indices
}

func genMesh(p []float32, i []uint32) (*mesh, int32) {
	m := newMesh()
	m.upload(p, i, gl.STATIC_DRAW)
	gl.BindVertexArray(0)
	return m, int32(len(i))
}

type mesh struct {
	vao, vbo, ebo uint32
	cleanup       *gpuCleanupEntry
}

func newMesh() *mesh {
	m := &mesh{}
	gl.GenVertexArrays(1, &m.vao)
	gl.GenBuffers(1, &m.vbo)
	gl.GenBuffers(1, &m.ebo)
	m.cleanup = trackGPUCleanup(m.releaseGL)
	gl.BindVertexArray(m.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, m.vbo)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, m.ebo)
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 5*4, nil)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(1, 2, gl.FLOAT, false, 5*4, 3*4)
	gl.EnableVertexAttribArray(1)
	gl.BindVertexArray(0)
	return m
}

func (m *mesh) upload(vertices []float32, indices []uint32, usage uint32) {
	if m == nil || m.vao == 0 {
		return
	}
	gl.BindVertexArray(m.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, m.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(vertices), usage)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*4, gl.Ptr(indices), usage)
}

func (m *mesh) Close() {
	if m == nil {
		return
	}
	if m.cleanup != nil {
		cleanup := m.cleanup
		m.cleanup = nil
		cleanup.release()
		return
	}
	m.releaseGL()
}

func (m *mesh) releaseGL() {
	if m == nil {
		return
	}
	if m.vao != 0 {
		gl.DeleteVertexArrays(1, &m.vao)
		m.vao = 0
	}
	if m.vbo != 0 {
		gl.DeleteBuffers(1, &m.vbo)
		m.vbo = 0
	}
	if m.ebo != 0 {
		gl.DeleteBuffers(1, &m.ebo)
		m.ebo = 0
	}
}

// Resources belong to the current game and must be deleted before GLFW terminates.
type gpuCleanupEntry struct {
	cleanup func()
	index   int
}

var gpuCleanup []*gpuCleanupEntry

func trackGPUCleanup(cleanup func()) *gpuCleanupEntry {
	entry := &gpuCleanupEntry{cleanup: cleanup, index: len(gpuCleanup)}
	gpuCleanup = append(gpuCleanup, entry)
	return entry
}

func (e *gpuCleanupEntry) release() {
	if e == nil || e.cleanup == nil {
		return
	}
	cleanup := e.cleanup
	e.cleanup = nil
	if e.index >= 0 && e.index < len(gpuCleanup) && gpuCleanup[e.index] == e {
		last := len(gpuCleanup) - 1
		gpuCleanup[e.index] = gpuCleanup[last]
		gpuCleanup[e.index].index = e.index
		gpuCleanup = gpuCleanup[:last]
	}
	cleanup()
}

func releaseGPU() {
	watchedShaders = nil
	shaderMap = nil
	cleanup := gpuCleanup
	gpuCleanup = nil
	for i := len(cleanup) - 1; i >= 0; i-- {
		cleanup[i].release()
	}
}
