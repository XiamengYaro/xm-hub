import { useEffect, useRef } from 'react';

interface AmbientWeatherLayerProps {
  bucket: 0 | 1 | 2 | 3; // 0: clear, 1: cloudy, 2: rain, 3: snow
  isDay: boolean;
  powerSaver: boolean;
}

interface Particle {
  x: number;
  y: number;
  vx: number;
  vy: number;
  size: number;
  alpha: number;
}

export function AmbientWeatherLayer({ bucket, isDay, powerSaver }: AmbientWeatherLayerProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const prefersReduced =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (powerSaver || prefersReduced) {
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      return;
    }

    let rafId = 0;
    let paused = document.hidden;
    let w = 0;
    let h = 0;
    let particles: Particle[] = [];

    const initParticles = () => {
      const count = bucket === 2 ? 75 : bucket === 3 ? 55 : bucket === 1 ? 14 : isDay ? 12 : 35;
      particles = Array.from({ length: count }, () => {
        if (bucket === 2) {
          return {
            x: Math.random() * w,
            y: Math.random() * h,
            vx: -1.6 - Math.random() * 1.0,
            vy: 11 + Math.random() * 5,
            size: 12 + Math.random() * 10,
            alpha: 0.14 + Math.random() * 0.16,
          };
        }
        if (bucket === 3) {
          return {
            x: Math.random() * w,
            y: Math.random() * h,
            vx: (Math.random() - 0.5) * 0.6,
            vy: 0.7 + Math.random() * 1.1,
            size: 1.5 + Math.random() * 2.3,
            alpha: 0.25 + Math.random() * 0.35,
          };
        }
        if (bucket === 1) {
          return {
            x: Math.random() * w,
            y: Math.random() * h * 0.55,
            vx: 0.15 + Math.random() * 0.2,
            vy: 0,
            size: 90 + Math.random() * 110,
            alpha: 0.03 + Math.random() * 0.035,
          };
        }
        return {
          x: Math.random() * w,
          y: Math.random() * h * (isDay ? 0.6 : 0.75),
          vx: (Math.random() - 0.5) * 0.15,
          vy: (Math.random() - 0.5) * 0.15,
          size: isDay ? 18 + Math.random() * 24 : 1 + Math.random() * 1.5,
          alpha: isDay ? 0.04 : 0.2 + Math.random() * 0.45,
        };
      });
    };

    const resize = () => {
      w = window.innerWidth;
      h = window.innerHeight;
      canvas.width = w;
      canvas.height = h;
      initParticles();
    };

    const tick = () => {
      ctx.clearRect(0, 0, w, h);

      for (const p of particles) {
        p.x += p.vx;
        p.y += p.vy;

        if (p.y > h + 20) {
          p.y = -20;
          p.x = Math.random() * w;
        }
        if (p.x < -p.size * 2) p.x = w + p.size;
        if (p.x > w + p.size * 2) p.x = -p.size;

        if (bucket === 2) {
          ctx.strokeStyle = `rgba(186, 230, 253, ${p.alpha})`;
          ctx.lineWidth = 1;
          ctx.beginPath();
          ctx.moveTo(p.x, p.y);
          ctx.lineTo(p.x + p.vx * 1.4, p.y + p.size);
          ctx.stroke();
        } else if (bucket === 3) {
          ctx.fillStyle = `rgba(241, 245, 249, ${p.alpha})`;
          ctx.beginPath();
          ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
          ctx.fill();
        } else if (bucket === 1) {
          const g = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, p.size);
          g.addColorStop(0, `rgba(226, 232, 240, ${p.alpha})`);
          g.addColorStop(1, 'rgba(226, 232, 240, 0)');
          ctx.fillStyle = g;
          ctx.fillRect(p.x - p.size, p.y - p.size, p.size * 2, p.size * 2);
        } else if (isDay) {
          const g = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, p.size);
          g.addColorStop(0, `rgba(253, 224, 71, ${p.alpha})`);
          g.addColorStop(1, 'rgba(253, 224, 71, 0)');
          ctx.fillStyle = g;
          ctx.fillRect(p.x - p.size, p.y - p.size, p.size * 2, p.size * 2);
        } else {
          ctx.fillStyle = `rgba(226, 232, 240, ${p.alpha})`;
          ctx.beginPath();
          ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
          ctx.fill();
        }
      }

      if (!paused) {
        rafId = requestAnimationFrame(tick);
      }
    };

    const onVisibility = () => {
      paused = document.hidden;
      if (!paused) {
        cancelAnimationFrame(rafId);
        rafId = requestAnimationFrame(tick);
      }
    };

    resize();
    tick();
    window.addEventListener('resize', resize);
    document.addEventListener('visibilitychange', onVisibility);

    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener('resize', resize);
      document.removeEventListener('visibilitychange', onVisibility);
    };
  }, [bucket, isDay, powerSaver]);

  return <canvas ref={canvasRef} className="absolute inset-0 w-full h-full pointer-events-none" />;
}
