export interface ShaderPresetMeta {
  id: 'mesh' | 'aurora' | 'starfield' | 'waves';
  name: string;
  desc: string;
}

export const SHADER_PRESETS: ShaderPresetMeta[] = [
  { id: 'mesh', name: '流体渐变 Mesh', desc: '丝滑有机多色融合流动' },
  { id: 'aurora', name: '极光天幕 Aurora', desc: '多层分形飘逸极光幕布' },
  { id: 'starfield', name: '深空星云 Starfield', desc: '视差星尘与微粒星云' },
  { id: 'waves', name: '流体光波 Waves', desc: '柔和几何干涉光波纹' },
];

const HEADER_PREFIX = `#version 300 es
precision highp float;
out vec4 xm_fragColor;
uniform float u_time;
uniform vec2 u_resolution;
uniform vec2 u_mouse;
uniform float u_daylight;
uniform float u_weather;
uniform vec3 u_color1;
uniform vec3 u_color2;
uniform vec3 u_color3;
`;

export const VERTEX_SHADER_300 = `#version 300 es
precision highp float;
const vec2 POS[3] = vec2[3](
  vec2(-1.0, -1.0),
  vec2( 3.0, -1.0),
  vec2(-1.0,  3.0)
);
void main() {
  gl_Position = vec4(POS[gl_VertexID], 0.0, 1.0);
}
`;

export const SHADER_SOURCES: Record<'mesh' | 'aurora' | 'starfield' | 'waves', string> = {
  mesh: `
void main() {
  vec2 uv = gl_FragCoord.xy / u_resolution.xy;
  float aspect = u_resolution.x / max(1.0, u_resolution.y);
  vec2 p = vec2((uv.x - 0.5) * aspect, uv.y - 0.5);
  vec2 m = vec2((u_mouse.x - 0.5) * aspect, u_mouse.y - 0.5) * 0.28;

  float t = u_time * 0.32;
  vec2 c1 = vec2(sin(t * 0.9) * 0.45, cos(t * 0.7) * 0.35) + m;
  vec2 c2 = vec2(cos(t * 0.8 + 1.7) * 0.50, sin(t * 1.1 + 0.8) * 0.40) - m * 0.6;
  vec2 c3 = vec2(sin(t * 0.6 + 3.4) * 0.42, cos(t * 0.95 + 2.1) * 0.44);

  float w1 = exp(-3.0 * dot(p - c1, p - c1));
  float w2 = exp(-2.8 * dot(p - c2, p - c2));
  float w3 = exp(-3.2 * dot(p - c3, p - c3));

  vec3 base = mix(vec3(0.025, 0.035, 0.075), vec3(0.11, 0.16, 0.28), u_daylight * 0.55);
  vec3 col = base + u_color1 * w1 * 0.68 + u_color2 * w2 * 0.62 + u_color3 * w3 * 0.55;
  float grain = fract(sin(dot(gl_FragCoord.xy, vec2(12.9898, 78.233))) * 43758.5453) * 0.018;
  xm_fragColor = vec4(clamp(col + grain, 0.0, 1.0), 1.0);
}
`,

  aurora: `
float hash(vec2 p) {
  return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453123);
}
float noise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  f = f * f * (3.0 - 2.0 * f);
  return mix(
    mix(hash(i), hash(i + vec2(1.0, 0.0)), f.x),
    mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), f.x),
    f.y
  );
}
float fbm(vec2 p) {
  float v = 0.0;
  float a = 0.5;
  for (int i = 0; i < 4; i++) {
    v += a * noise(p);
    p = p * 2.04 + vec2(1.7, 9.2);
    a *= 0.5;
  }
  return v;
}
void main() {
  vec2 uv = gl_FragCoord.xy / u_resolution.xy;
  float t = u_time * 0.18;
  vec2 p = vec2(uv.x * 2.4 + (u_mouse.x - 0.5) * 0.25, uv.y * 1.4);

  float band1 = exp(-7.0 * abs(uv.y - 0.52 - 0.16 * sin(p.x * 1.4 + t) - 0.12 * fbm(p + vec2(t, -t * 0.5))));
  float band2 = exp(-6.0 * abs(uv.y - 0.38 - 0.14 * cos(p.x * 1.1 - t * 0.8) - 0.14 * fbm(p * 1.3 + vec2(-t * 0.6, t))));

  vec3 sky = mix(vec3(0.02, 0.03, 0.07), vec3(0.07, 0.13, 0.24), uv.y * 0.7 + u_daylight * 0.35);
  vec3 col = sky + u_color1 * band1 * 0.72 + mix(u_color2, u_color3, uv.x) * band2 * 0.64;
  xm_fragColor = vec4(clamp(col, 0.0, 1.0), 1.0);
}
`,

  starfield: `
float hash21(vec2 p) {
  p = fract(p * vec2(234.34, 435.345));
  p += dot(p, p + 34.23);
  return fract(p.x * p.y);
}
float starLayer(vec2 uv, float scale, float t) {
  vec2 gv = fract(uv * scale) - 0.5;
  vec2 id = floor(uv * scale);
  float h = hash21(id);
  if (h < 0.78) return 0.0;
  vec2 off = vec2(h - 0.5, fract(h * 37.3) - 0.5) * 0.65;
  float d = length(gv - off);
  float twinkle = 0.6 + 0.4 * sin(t * (1.5 + fract(h * 19.1) * 2.5) + h * 6.28);
  return smoothstep(0.08, 0.0, d) * twinkle;
}
void main() {
  vec2 uv = (gl_FragCoord.xy - 0.5 * u_resolution.xy) / max(1.0, u_resolution.y);
  vec2 drift = vec2(u_time * 0.015, u_time * 0.008) + (u_mouse - 0.5) * 0.06;

  float s = 0.0;
  s += starLayer(uv + drift * 0.4, 9.0, u_time) * 0.55;
  s += starLayer(uv + drift * 0.9 + 3.1, 15.0, u_time) * 0.85;
  s += starLayer(uv + drift * 1.4 + 7.4, 24.0, u_time) * 1.0;

  float nebula = exp(-2.2 * length(uv - vec2(0.15 * sin(u_time * 0.1), 0.1 * cos(u_time * 0.12))));
  vec3 bg = mix(vec3(0.015, 0.02, 0.045), vec3(0.04, 0.08, 0.16), u_daylight * 0.4);
  vec3 col = bg + mix(u_color2, u_color1, uv.x + 0.5) * nebula * 0.32 + mix(u_color1, vec3(1.0), 0.7) * s;
  xm_fragColor = vec4(clamp(col, 0.0, 1.0), 1.0);
}
`,

  waves: `
void main() {
  vec2 uv = gl_FragCoord.xy / u_resolution.xy;
  vec2 p = uv * 2.0 - 1.0;
  p.x *= u_resolution.x / max(1.0, u_resolution.y);
  p += (u_mouse - 0.5) * 0.18;

  float t = u_time * 0.45;
  float acc = 0.0;
  for (int i = 0; i < 4; i++) {
    float fi = float(i);
    float wave = sin(p.x * (1.8 + fi * 0.55) + t + fi * 1.3) * 0.22;
    float d = abs(p.y - wave + (fi - 1.5) * 0.18);
    acc += exp(-14.0 * d);
  }

  vec3 bg = mix(vec3(0.025, 0.032, 0.068), vec3(0.08, 0.14, 0.26), u_daylight * 0.45);
  vec3 waveCol = mix(u_color1, u_color2, uv.x);
  waveCol = mix(waveCol, u_color3, 0.5 + 0.5 * sin(t + uv.y * 3.0));
  vec3 col = bg + waveCol * acc * 0.42;
  xm_fragColor = vec4(clamp(col, 0.0, 1.0), 1.0);
}
`,
};

export const CUSTOM_SHADER_TEMPLATE = `// 可直接编写 Shadertoy 风格 mainImage，可用全局变量：
// u_time, u_resolution, u_mouse, u_daylight, u_weather, u_color1, u_color2, u_color3
void mainImage(out vec4 fragColor, in vec2 fragCoord) {
  vec2 uv = fragCoord / u_resolution.xy;
  float wave = 0.5 + 0.5 * sin(uv.x * 4.0 + u_time * 0.8 + uv.y * 2.5);
  vec3 col = mix(u_color1 * 0.45, u_color2 * 0.55, wave);
  col = mix(col, u_color3 * 0.4, uv.y * 0.5);
  fragColor = vec4(col, 1.0);
}
`;

export function buildFragmentShaderSource(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) {
    return HEADER_PREFIX + SHADER_SOURCES.mesh;
  }
  if (trimmed.includes('#version 300 es')) {
    return trimmed;
  }
  if (trimmed.includes('mainImage')) {
    return (
      HEADER_PREFIX +
      trimmed +
      `\nvoid main() {\n  mainImage(xm_fragColor, gl_FragCoord.xy);\n}\n`
    );
  }
  return HEADER_PREFIX + trimmed;
}

export function compileAndValidateFragmentShader(raw: string): { ok: boolean; error?: string } {
  const canvas = document.createElement('canvas');
  const gl = canvas.getContext('webgl2');
  if (!gl) {
    return { ok: false, error: '当前浏览器不支持 WebGL2' };
  }
  const shader = gl.createShader(gl.FRAGMENT_SHADER);
  if (!shader) {
    return { ok: false, error: '无法创建 WebGL2 着色器对象' };
  }
  const src = buildFragmentShaderSource(raw);
  gl.shaderSource(shader, src);
  gl.compileShader(shader);
  const ok = Boolean(gl.getShaderParameter(shader, gl.COMPILE_STATUS));
  const info = gl.getShaderInfoLog(shader) || '';
  gl.deleteShader(shader);
  if (!ok) {
    return { ok: false, error: info.trim() || 'GLSL 编译失败' };
  }
  return { ok: true };
}
