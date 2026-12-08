import { useEffect, useState } from 'react';
import { Cloud, CloudRain, CloudSnow, Sun } from 'lucide-react';
import { useAppStore } from '../../stores/useAppStore';
import type { Service } from '../../types/api';

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];

export function ClockWeatherWidget({ service }: { service: Service }) {
  const weather = useAppStore((s) => s.weather);
  const appearance = useAppStore((s) => s.appearance);
  const fetchWeather = useAppStore((s) => s.fetchWeather);
  const setAppearanceOpen = useAppStore((s) => s.setAppearanceOpen);
  const editMode = useAppStore((s) => s.editMode);

  const [now, setNow] = useState(() => new Date());

  useEffect(() => {
    const t = window.setInterval(() => setNow(new Date()), 15000);
    return () => window.clearInterval(t);
  }, []);

  useEffect(() => {
    if (!weather) {
      void fetchWeather();
    }
  }, [weather, fetchWeather]);

  const hh = String(now.getHours()).padStart(2, '0');
  const mm = String(now.getMinutes()).padStart(2, '0');
  const dateLabel = `${now.getMonth() + 1}月${now.getDate()}日 ${WEEKDAYS[now.getDay()]}`;

  const bucket = weather?.bucket ?? 0;
  const WeatherIcon =
    bucket === 2 ? CloudRain : bucket === 3 ? CloudSnow : bucket === 1 ? Cloud : Sun;

  if (service.card_size === '1x1') {
    return (
      <div
        onClick={() => {
          if (!editMode) setAppearanceOpen(true, 'ambient');
        }}
        className="h-full p-3 flex flex-col items-center justify-center text-center cursor-pointer select-none"
      >
        <div className="text-xl font-semibold tracking-tight tabular-nums">
          {hh}:{mm}
        </div>
        <div className="mt-1 flex items-center gap-1 text-[11px] text-[var(--text-secondary)]">
          <WeatherIcon size={12} style={{ color: 'var(--accent)' }} />
          <span>{weather?.available ? `${weather.temp_c.toFixed(0)}°` : dateLabel}</span>
        </div>
      </div>
    );
  }

  return (
    <div
      onClick={() => {
        if (!editMode) setAppearanceOpen(true, 'ambient');
      }}
      className="h-full p-4 flex flex-col justify-between cursor-pointer select-none"
    >
      <div className="flex items-start justify-between gap-2">
        <div>
          <div className="text-3xl font-semibold tracking-tight tabular-nums leading-none">
            {hh}:{mm}
          </div>
          <div className="text-xs text-[var(--text-secondary)] mt-1.5">{dateLabel}</div>
        </div>
        <div className="w-10 h-10 rounded-xl bg-[var(--accent-soft)] flex items-center justify-center shrink-0">
          <WeatherIcon size={20} style={{ color: 'var(--accent)' }} />
        </div>
      </div>

      <div className="flex items-center justify-between text-xs text-[var(--text-secondary)] pt-2 border-t border-[var(--card-border)]">
        <span className="truncate">{appearance.weather_city || '本地气象'}</span>
        {weather?.available ? (
          <span className="tabular-nums font-medium text-[var(--text-primary)]">
            {weather.label} {weather.temp_c.toFixed(1)}°C
          </span>
        ) : (
          <span className="text-[var(--text-muted)]">点击配置城市</span>
        )}
      </div>
    </div>
  );
}
