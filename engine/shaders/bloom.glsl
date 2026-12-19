#version 410

in vec2 texCoord;
out vec4 frag_colour;

uniform sampler2D u_texture;
uniform vec2 axis;
uniform float gain;
uniform int steps;

void main() {
    // Gaussian with the outer samples at 2.5 standard deviations.
    vec3 sum = vec3(0.0);
    float total = 0.0;
    for (int i = -steps; i <= steps; ++i) {
        float t = float(i) / float(steps);
        float weight = exp(-3.125 * t * t);
        sum += texture(u_texture, texCoord + axis * t).rgb * weight;
        total += weight;
    }
    frag_colour = vec4(sum * (gain / total), 0.0);
}
