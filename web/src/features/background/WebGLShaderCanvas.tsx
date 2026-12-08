import { useEffect, useRef } from 'react';
import {
  SHADER_SOURCES,
  VERTEX_SHADER_300,
  buildFragmentShaderSource,
} from './shaders/presets';

interface WebGLShaderCanvasProps {
  preset: string;
  customShader: string;
  colors: string[];
  speed: number;
  daylight: number;
  weatherBucket: number;
  powerSaver: boolean;
  onFallback: (reason: string) => void;
}

function hexToVec3(hex: string, fallback: [number, number, number]): [number, number, number] {
  const clean = (hex || '').replace('#', '').trim();
  if (!/^[0-9a-fA-F]{6}$/.test(clean)) return fallback;
  return [
    parseInt(clean.slice(0, 2), 16) / 255,
    parseInt(clean.slice(2, 4), 16) / 255,
    parseInt(clean.slice(4, 6), 16) / 255,
  ];
}

export function WebGLShaderCanvas({
  preset,
  customShader,
  colors,
  speed,
  daylight,
  weatherBucket,
  powerSaver,
  onFallback,
}: WebGLShaderCanvasProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const dynamicRef = useRef({ colors, speed, daylight, weatherBucket });
  dynamicRef.current = { colors, speed, daylight, weatherBucket };

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const gl = canvas.getContext('webgl2', {
      alpha: false,
      antialias: false,
      depth: false,
      stencil: false,
      powerPreference: 'low-power',
    });
    if (!gl) {
      onFallback('WebGL2 不可用，已降级为静态渐变背景');
      return;
    }

    const vs = gl.createShader(gl.VERTEX_SHADER);
    const fs = gl.createShader(gl.FRAGMENT_SHADER);
    const prog = gl.createProgram();
    const vao = gl.createVertexArray();
    if (!vs || !fs || !prog || !vao) {
      onFallback('WebGL2 初始化失败，已降级为静态背景');
      return;
    }

    const fragRaw =
      preset === 'custom' && customShader.trim()
        ? customShader
        : SHADER_SOURCES[(preset as keyof typeof SHADER_SOURCES)] || SHADER_SOURCES.mesh;

    gl.shaderSource(vs, VERTEX_SHADER_300);
    gl.compileShader(vs);
    gl.shaderSource(fs, buildFragmentShaderSource(fragRaw));
    gl.compileShader(fs);

    if (!gl.getShaderParameter(fs, gl.COMPILE_STATUS)) {
      const log = gl.getShaderInfoLog(fs) || '着色器编译错误';
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteProgram(prog);
      gl.deleteVertexArray(vao);
      onFallback(`自定义 Shader 编译失败：${log.slice(0, 120)}`);
      return;
    }

    gl.attachShader(prog, vs);
    gl.attachShader(prog, fs);
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteProgram(prog);
      gl.deleteVertexArray(vao);
      onFallback('Shader 链接失败，已降级为静态渐变');
      return;
    }

    const uTime = gl.getUniformLocation(prog, 'u_time');
    const uRes = gl.getUniformLocation(prog, 'u_resolution');
    const uMouse = gl.getUniformLocation(prog, 'u_mouse');
    const uDay = gl.getUniformLocation(prog, 'u_daylight');
    const uWeather = gl.getUniformLocation(prog, 'u_weather');
    const uC1 = gl.getUniformLocation(prog, 'u_color1');
    const uC2 = gl.getUniformLocation(prog, 'u_color2');
    const uC3 = gl.getUniformLocation(prog, 'u_color3');

    const prefersReduced =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const staticMode = powerSaver || prefersReduced;

    let rafId = 0;
    let paused = document.hidden;
    let simTime = 0;
    let lastTs = performance.now();
    let targetMouse = [0.5, 0.5];
    let curMouse = [0.5, 0.5];
    let lowFpsAccum = 0;
    let frameCount = 0;
    let fpsWindowStart = performance.now();
    let contextLost = false;

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
      canvas.width = Math.max(1, Math.floor(window.innerWidth * dpr));
      canvas.height = Math.max(1, Math.floor(window.innerHeight * dpr));
      gl.viewport(0, 0, canvas.width, canvas.height);
    };

    const renderFrame = (now: number) => {
      if (contextLost) return;
      const dt = Math.min(0.1, (now - lastTs) / 1000);
      lastTs = now;

      const dyn = dynamicRef.current;
      if (!staticMode) {
        simTime += dt * (dyn.speed || 1);
      }
      curMouse[0] += (targetMouse[0] - curMouse[0]) * 0.08;
      curMouse[1] += (targetMouse[1] - curMouse[1]) * 0.08;

      const c1 = hexToVec3(dyn.colors[0], [0.22, 0.74, 0.97]);
      const c2 = hexToVec3(dyn.colors[1], [0.39, 0.4, 0.95]);
      const c3 = hexToVec3(dyn.colors[2], [0.06, 0.73, 0.51]);

      gl.useProgram(prog);
      gl.bindVertexArray(vao);
      gl.uniform1f(uTime, simTime);
      gl.uniform2f(uRes, canvas.width, canvas.height);
      gl.uniform2f(uMouse, curMouse[0], curMouse[1]);
      gl.uniform1f(uDay, dyn.daylight);
      gl.uniform1f(uWeather, dyn.weatherBucket);
      gl.uniform3f(uC1, c1[0], c1[1], c1[2]);
      gl.uniform3f(uC2, c2[0], c2[1], c2[2]);
      gl.uniform3f(uC3, c3[0], c3[1], c3[2]);
      gl.drawArrays(gl.TRIANGLES, 0, 3);

      // 3-second FPS watchdog
      if (!staticMode) {
        frameCount++;
        const elapsed = now - fpsWindowStart;
        if (elapsed >= 1000) {
          const fps = (frameCount * 1000) / elapsed;
          frameCount = 0;
          fpsWindowStart = now;
          if (fps < 15) {
            lowFpsAccum++;
            if (lowFpsAccum >= 3) {
              onFallback('检测到持续低帧率 (<15 FPS)，已自动降级以保护性能');
              return;
            }
          } else {
            lowFpsAccum = 0;
          }
        }
        if (!paused) {
          rafId = requestAnimationFrame(renderFrame);
        }
      }
    };

    const onMouseMove = (e: MouseEvent) => {
      targetMouse = [
        e.clientX / Math.max(1, window.innerWidth),
        1 - e.clientY / Math.max(1, window.innerHeight),
      ];
    };

    const onVisibility = () => {
      paused = document.hidden;
      if (!paused && !staticMode && !contextLost) {
        lastTs = performance.now();
        fpsWindowStart = performance.now();
        frameCount = 0;
        cancelAnimationFrame(rafId);
        rafId = requestAnimationFrame(renderFrame);
      }
    };

    const onContextLost = (e: Event) => {
      e.preventDefault();
      contextLost = true;
      cancelAnimationFrame(rafId);
      onFallback('WebGL 上下文丢失，已降级为静态渐变背景');
    };

    resize();
    renderFrame(performance.now());
    window.addEventListener('resize', resize);
    window.addEventListener('mousemove', onMouseMove, { passive: true });
    document.addEventListener('visibilitychange', onVisibility);
    canvas.addEventListener('webglcontextlost', onContextLost);

    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener('resize', resize);
      window.removeEventListener('mousemove', onMouseMove);
      document.removeEventListener('visibilitychange', onVisibility);
      canvas.removeEventListener('webglcontextlost', onContextLost);
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteProgram(prog);
      gl.deleteVertexArray(vao);
    };
  }, [preset, customShader, powerSaver, onFallback]);

  return <canvas ref={canvasRef} className="w-full h-full block" />;
}
