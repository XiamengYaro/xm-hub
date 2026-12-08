import { useCallback, useEffect, useRef, useState } from 'react';
import { computeDaylightFactor } from '../../lib/daylight';
import { resolveEffectiveTheme, useAppStore } from '../../stores/useAppStore';
import { AmbientWeatherLayer } from './AmbientWeatherLayer';
import { ImageSlideshowLayer } from './ImageSlideshowLayer';
import { VideoLayer } from './VideoLayer';
import { WebGLShaderCanvas } from './WebGLShaderCanvas';

interface PresetPalette {
  bgDark: string;
  bgLight: string;
  blobs: [string, string, string];
}

const PRESETS: Record<string, PresetPalette> = {
  'aurora-slate': {
    bgDark: '#060913',
    bgLight: '#eef3fb',
    blobs: ['rgba(56, 189, 248, 0.34)', 'rgba(99, 102, 241, 0.28)', 'rgba(16, 185, 129, 0.22)'],
  },
  'midnight-ocean': {
    bgDark: '#040b18',
    bgLight: '#e6f0fa',
    blobs: ['rgba(14, 165, 233, 0.38)', 'rgba(37, 99, 235, 0.30)', 'rgba(139, 92, 246, 0.22)'],
  },
  'warm-dusk': {
    bgDark: '#120914',
    bgLight: '#fbf1ef',
    blobs: ['rgba(244, 114, 182, 0.28)', 'rgba(251, 146, 60, 0.24)', 'rgba(139, 92, 246, 0.26)'],
  },
  'emerald-mist': {
    bgDark: '#041210',
    bgLight: '#ebf7f3',
    blobs: ['rgba(16, 185, 129, 0.30)', 'rgba(20, 184, 166, 0.26)', 'rgba(56, 189, 248, 0.22)'],
  },
};

export function BackgroundStage() {
  const appearance = useAppStore((s) => s.appearance);
  const weather = useAppStore((s) => s.weather);
  const safeMode = useAppStore((s) => s.safeMode);
  const canvasRef = useRef<HTMLCanvasElement | null>(null);

  const [shaderFallbackReason, setShaderFallbackReason] = useState<string>('');

  const skin = appearance.skin || 'minimal-bento';
  const bgType = appearance.bg_type || 'skin';
  const effectiveTheme = resolveEffectiveTheme(appearance, weather);
  const isLight = effectiveTheme === 'light';
  const palette = PRESETS[appearance.bg_preset] || PRESETS['aurora-slate'];

  const daylight = appearance.ambient_day_night
    ? computeDaylightFactor(new Date(), weather?.sunrise, weather?.sunset)
    : isLight
      ? 0.85
      : 0.15;

  useEffect(() => {
    setShaderFallbackReason('');
  }, [bgType, appearance.bg_preset, appearance.custom_shader]);

  const handleShaderFallback = useCallback((reason: string) => {
    setShaderFallbackReason(reason);
  }, []);

  const showMeshCanvas =
    (bgType === 'skin' && skin === 'liquid-glass') ||
    bgType === 'gradient' ||
    (bgType === 'shader' && Boolean(shaderFallbackReason));

  useEffect(() => {
    if (!showMeshCanvas) return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const prefersReduced =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const staticMode = appearance.power_saver || prefersReduced;

    let rafId = 0;
    let paused = document.hidden;
    let time = 0;
    let lastTs = performance.now();

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
      canvas.width = Math.max(1, Math.floor(window.innerWidth * dpr * 0.5));
      canvas.height = Math.max(1, Math.floor(window.innerHeight * dpr * 0.5));
    };

    const drawFrame = (now: number) => {
      const dt = Math.min(0.05, (now - lastTs) / 1000);
      lastTs = now;
      if (!staticMode) {
        time += dt * 0.25;
      }

      const w = canvas.width;
      const h = canvas.height;
      ctx.clearRect(0, 0, w, h);

      const blobs = [
        {
          x: w * (0.28 + Math.sin(time * 0.9) * 0.14),
          y: h * (0.25 + Math.cos(time * 0.7) * 0.12),
          r: Math.max(w, h) * 0.52,
          color: palette.blobs[0],
        },
        {
          x: w * (0.74 + Math.cos(time * 0.8) * 0.14),
          y: h * (0.38 + Math.sin(time * 1.1) * 0.14),
          r: Math.max(w, h) * 0.48,
          color: palette.blobs[1],
        },
        {
          x: w * (0.48 + Math.sin(time * 0.6 + 2.0) * 0.16),
          y: h * (0.78 + Math.cos(time * 0.85 + 1.0) * 0.12),
          r: Math.max(w, h) * 0.5,
          color: palette.blobs[2],
        },
      ];

      for (const b of blobs) {
        const grad = ctx.createRadialGradient(b.x, b.y, 0, b.x, b.y, b.r);
        grad.addColorStop(0, b.color);
        grad.addColorStop(1, 'rgba(0, 0, 0, 0)');
        ctx.fillStyle = grad;
        ctx.fillRect(0, 0, w, h);
      }

      if (!staticMode && !paused) {
        rafId = requestAnimationFrame(drawFrame);
      }
    };

    const onVisibility = () => {
      paused = document.hidden;
      if (!paused && !staticMode) {
        lastTs = performance.now();
        cancelAnimationFrame(rafId);
        rafId = requestAnimationFrame(drawFrame);
      }
    };

    resize();
    drawFrame(performance.now());
    window.addEventListener('resize', resize);
    document.addEventListener('visibilitychange', onVisibility);

    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener('resize', resize);
      document.removeEventListener('visibilitychange', onVisibility);
    };
  }, [showMeshCanvas, palette, appearance.power_saver]);

  const shaderPreset =
    safeMode && appearance.bg_preset === 'custom' ? 'mesh' : appearance.bg_preset || 'mesh';

  const dayTintStyle: React.CSSProperties | undefined = appearance.ambient_day_night
    ? {
        background:
          daylight > 0.68
            ? 'radial-gradient(ellipse 80% 50% at 75% 0%, rgba(56, 189, 248, 0.14), transparent 70%)'
            : daylight > 0.18
              ? 'radial-gradient(ellipse 85% 55% at 50% 0%, rgba(251, 146, 60, 0.16), rgba(139, 92, 246, 0.10) 55%, transparent 80%)'
              : 'radial-gradient(ellipse 80% 60% at 30% 0%, rgba(30, 58, 138, 0.22), transparent 75%)',
      }
    : undefined;

  return (
    <div
      className="fixed inset-0 z-0 pointer-events-none overflow-hidden transition-colors duration-500"
      style={{
        backgroundColor:
          bgType === 'gradient' || (bgType === 'skin' && skin === 'liquid-glass')
            ? isLight
              ? palette.bgLight
              : palette.bgDark
            : 'var(--bg-base)',
      }}
    >
      {/* Layer 1: Skin Base / Gradient / Image / Slideshow / Video */}
      {bgType === 'skin' && skin === 'minimal-bento' && (
        <div
          className="absolute inset-x-0 top-0 h-[420px]"
          style={{
            background: isLight
              ? 'radial-gradient(ellipse 80% 50% at 50% -15%, color-mix(in srgb, var(--accent) 8%, transparent), transparent 75%)'
              : 'radial-gradient(ellipse 80% 50% at 50% -15%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 75%)',
          }}
        />
      )}

      {bgType === 'skin' && skin === 'pure-clean' && (
        <div
          className="absolute inset-0"
          style={{
            backgroundImage: `radial-gradient(${
              isLight ? 'rgba(15, 23, 42, 0.08)' : 'rgba(255, 255, 255, 0.075)'
            } 1px, transparent 1px)`,
            backgroundSize: '22px 22px',
          }}
        />
      )}

      {bgType === 'skin' && skin === 'swiss-compact' && (
        <div
          className="absolute inset-0"
          style={{
            backgroundImage: `linear-gradient(to right, ${
              isLight ? 'rgba(17, 17, 17, 0.045)' : 'rgba(255, 255, 255, 0.045)'
            } 1px, transparent 1px), linear-gradient(to bottom, ${
              isLight ? 'rgba(17, 17, 17, 0.045)' : 'rgba(255, 255, 255, 0.045)'
            } 1px, transparent 1px)`,
            backgroundSize: '32px 32px',
          }}
        />
      )}

      {bgType === 'skin' && skin === 'cyber-ambient' && (
        <div
          className="absolute inset-0"
          style={{
            background:
              'radial-gradient(circle at 15% 10%, color-mix(in srgb, var(--accent) 18%, transparent), transparent 45%), radial-gradient(circle at 85% 88%, rgba(168, 85, 247, 0.14), transparent 48%)',
          }}
        />
      )}

      {showMeshCanvas && <canvas ref={canvasRef} className="w-full h-full opacity-95 block" />}

      {bgType === 'image' && appearance.bg_image_url && (
        <ImageSlideshowLayer urls={[appearance.bg_image_url]} intervalMinutes={60} />
      )}

      {bgType === 'slideshow' && appearance.bg_slideshow_urls?.length > 0 && (
        <ImageSlideshowLayer
          urls={appearance.bg_slideshow_urls}
          intervalMinutes={appearance.bg_slideshow_minutes || 5}
        />
      )}

      {bgType === 'video' && appearance.bg_video_url && (
        <VideoLayer
          src={appearance.bg_video_url}
          poster={appearance.bg_video_poster_url}
          powerSaver={appearance.power_saver}
        />
      )}

      {/* Layer 2: WebGL2 Shader */}
      {bgType === 'shader' && !shaderFallbackReason && (
        <WebGLShaderCanvas
          preset={shaderPreset}
          customShader={safeMode ? '' : appearance.custom_shader || ''}
          colors={appearance.shader_colors || ['#38bdf8', '#6366f1', '#10b981']}
          speed={appearance.shader_speed || 1}
          daylight={daylight}
          weatherBucket={weather?.bucket ?? 0}
          powerSaver={appearance.power_saver}
          onFallback={handleShaderFallback}
        />
      )}

      {/* Layer 3: Day/Night & Weather Ambient */}
      {dayTintStyle && <div className="absolute inset-0 transition-all duration-700" style={dayTintStyle} />}

      {appearance.ambient_weather && (
        <AmbientWeatherLayer
          bucket={weather?.bucket ?? 0}
          isDay={weather?.is_day ?? daylight >= 0.45}
          powerSaver={appearance.power_saver}
        />
      )}

      {/* Layer 4: Scrim readability overlay */}
      {(bgType !== 'skin' || skin === 'liquid-glass') && (
        <div
          className="absolute inset-0 transition-opacity duration-300"
          style={{
            background: isLight
              ? `rgba(255, 255, 255, ${appearance.scrim_opacity * 0.45})`
              : `rgba(2, 6, 23, ${appearance.scrim_opacity})`,
          }}
        />
      )}

      {shaderFallbackReason && (
        <div className="fixed bottom-4 left-4 z-50 px-3 py-1.5 rounded-xl bg-amber-500/20 border border-amber-400/40 text-amber-200 text-[11px]">
          {shaderFallbackReason}
        </div>
      )}
    </div>
  );
}
