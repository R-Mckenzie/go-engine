#version 410

#define  MAX_LIGHTS 15

//attributes from vertex shader
in vec2 texCoord;
in vec2 worldPos;

layout(location = 0) out vec4 frag_colour;
layout(location = 1) out vec4 emission;

uniform sampler2D u_texture;   //diffuse map
uniform sampler2D u_normals;   //normal map

uniform bool useNormals;
uniform bool mirrorNormal;
uniform int lightCount;
uniform sampler2D u_emission;
uniform float emissionStrength;
uniform vec2 spriteEffects; // transparency, white flash

//values used for shading algorithm...
uniform vec4 ambientLight;    //ambient RGBA -- alpha is intensity 
uniform vec4 lightPos[MAX_LIGHTS];        // XY, height, radius (zero for legacy lights)
uniform vec4 lightColour[MAX_LIGHTS];      //light RGBA -- alpha is intensity
uniform vec3 falloff[MAX_LIGHTS];         //attenuation coefficients

void main() {
	vec4 diffuseColour = texture(u_texture, texCoord);
	if (diffuseColour.a < 0.1){
		discard;
	}

	vec3 normalMap;
	if (useNormals) {
		normalMap = texture(u_normals, texCoord).rgb;
	} else {
		normalMap = vec3(0.5, 0.5, 1.0);
	}

	vec3 n = normalMap * 2.0 - 1.0;
    vec3 N = dot(n, n) > 0.0 ? normalize(n) : vec3(0.0, 0.0, 1.0);
    if (useNormals && mirrorNormal) N.x = -N.x;

    vec3 diffuse = vec3(0.0);
	//pre-multiply ambient color with intensity

	for (int i = 0; i < lightCount; i++) {
		if (lightColour[i].a != 0) {
			// World Y points down, while normal maps use positive Y up.
			vec3 lightDir = vec3((lightPos[i].xy - worldPos) * vec2(1.0, -1.0), lightPos[i].z);

			float radius = lightPos[i].w;
			if (radius > 0.0) {
				if (lightDir.z <= 0.0 || radius * radius == 0.0) continue;
				float q = dot(lightDir.xy, lightDir.xy) / (radius * radius);
				if (q >= 4.0) continue;
				// At one radius q=1 and gain=0.1. Fade out by two radii.
				float gain = (1.0 - smoothstep(1.0, 4.0, q)) / (1.0 + 9.0 * q);
				// Divide Lambert response by that of a flat surface (height / D).
				float response = max(dot(N, lightDir) / lightDir.z, 0.0);
				diffuse += lightColour[i].rgb * lightColour[i].a * gain * response;
				continue;
			}

			//Determine distance (used for attenuation) BEFORE we normalize our lightDir
			float D = length(lightDir);

			//normalize our vectors
			if (D <= 0.0) continue;
			vec3 L = lightDir / D;
			
			//Pre-multiply light color with intensity
			//Then perform "N dot L" to determine our diffuse term

			vec3 reducedFalloff = falloff[i] / 1000;
			//calculate attenuation
			float denominator = dot(reducedFalloff, vec3(1.0, D, D*D));
			if (denominator <= 0.0) continue;
			float attenuation = 1.0 / denominator;
			
			//the calculation which brings it all together
			diffuse += attenuation * (lightColour[i].rgb * lightColour[i].a) * max(dot(N, L), 0.0);
		}
	}

    //pre-multiply ambient color with intensity
	vec3 ambient = ambientLight.rgb * ambientLight.a;
	//the calculation which brings it all together
	vec3 intensity = min(vec3(1.0), ambient + diffuse); // Cap reflected light before adding HDR emission.
	vec3 finalColor = diffuseColour.rgb * intensity;
	vec3 emitted = vec3(0.0);
    if (emissionStrength > 0.0) {
        vec4 glow = texture(u_emission, texCoord);
        emitted = glow.rgb * glow.a * emissionStrength;
        finalColor += emitted;
    }
    frag_colour = vec4(mix(finalColor, vec3(1.0), spriteEffects.y), diffuseColour.a * (1.0 - spriteEffects.x));
    emission = vec4(emitted * (1.0 - spriteEffects.y), frag_colour.a);
}

