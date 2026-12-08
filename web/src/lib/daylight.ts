/**
 * Computes a smooth 0.0 (midnight) -> 1.0 (solar noon) daylight curve based on
 * current wall time and optional Open-Meteo sunrise/sunset ISO timestamps.
 */
export function computeDaylightFactor(
  now: Date = new Date(),
  sunriseISO?: string,
  sunsetISO?: string
): number {
  const curMin = now.getHours() * 60 + now.getMinutes();

  let sunriseMin = 6 * 60 + 15;
  let sunsetMin = 18 * 60 + 15;

  if (sunriseISO && sunriseISO.includes('T')) {
    const d = new Date(sunriseISO);
    if (!Number.isNaN(d.getTime())) {
      sunriseMin = d.getHours() * 60 + d.getMinutes();
    }
  }
  if (sunsetISO && sunsetISO.includes('T')) {
    const d = new Date(sunsetISO);
    if (!Number.isNaN(d.getTime())) {
      sunsetMin = d.getHours() * 60 + d.getMinutes();
    }
  }

  const transition = 75; // 75 min dawn/dusk smooth ramp
  if (curMin < sunriseMin - transition || curMin > sunsetMin + transition) {
    return 0;
  }
  if (curMin >= sunriseMin - transition && curMin < sunriseMin + transition) {
    return smoothstep((curMin - (sunriseMin - transition)) / (transition * 2));
  }
  if (curMin > sunsetMin - transition && curMin <= sunsetMin + transition) {
    return 1 - smoothstep((curMin - (sunsetMin - transition)) / (transition * 2));
  }
  return 1;
}

export function getDayPhaseLabel(factor: number, hour: number): string {
  if (factor >= 0.72) return '白天';
  if (factor <= 0.15) return '深夜';
  return hour < 12 ? '黎明' : '黄昏';
}

function smoothstep(t: number): number {
  const c = Math.max(0, Math.min(1, t));
  return c * c * (3 - 2 * c);
}
