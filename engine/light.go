package engine

import "github.com/go-gl/mathgl/mgl32"

// Light describes a point light submitted for one draw.
type Light struct {
	Colour   mgl32.Vec4
	Falloffs mgl32.Vec3
	position mgl32.Vec3
}

// NewLight places a light at world coordinates x, y and height z in pixels.
// The RGB components are multiplied by intensity. The default shader scales
// brightness by 1000 / (f1 + f2*d + f3*d*d) at distance d from the light.
// Use positive falloff coefficients to keep the denominator above zero.
func NewLight(x, y, z, r, g, b, f1, f2, f3, intensity float32) Light {
	colour := mgl32.Vec4{r, g, b, intensity}

	return Light{
		position: mgl32.Vec3{x, y, z},
		Colour:   colour,
		Falloffs: mgl32.Vec3{f1, f2, f3},
	}
}
