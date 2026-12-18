#version 410

//attributes from vertex shader
in vec2 texCoord;

out vec4 frag_colour;

uniform sampler2D u_texture;   //diffuse map
uniform vec4 u_colour;
uniform bool u_solid;

void main() {
	frag_colour = u_solid ? u_colour : texture(u_texture, texCoord) * u_colour;
}
