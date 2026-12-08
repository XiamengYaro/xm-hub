import {
  Activity,
  Bookmark,
  Box,
  Camera,
  Cloud,
  Compass,
  Cpu,
  Database,
  Download,
  FileText,
  Film,
  Folder,
  Gauge,
  Globe,
  HardDrive,
  Home,
  Layers,
  Lock,
  Music,
  Router,
  Server,
  Settings,
  Shield,
  Terminal,
  Tv,
  Wifi,
  type LucideIcon,
} from 'lucide-react';
import type { IconStyle, IconType } from '../types/api';

export const LUCIDE_ICON_MAP: Record<string, LucideIcon> = {
  Globe,
  Server,
  Film,
  Music,
  Folder,
  Database,
  HardDrive,
  Shield,
  Terminal,
  Cpu,
  Download,
  Cloud,
  Camera,
  Home,
  Router,
  Box,
  Gauge,
  Activity,
  Lock,
  Settings,
  Wifi,
  Tv,
  FileText,
  Layers,
  Bookmark,
  Compass,
};

export const LUCIDE_ICON_NAMES = Object.keys(LUCIDE_ICON_MAP);

interface ServiceIconProps {
  iconType: IconType;
  iconValue: string;
  iconStyle?: IconStyle;
  name: string;
  size?: 'sm' | 'md' | 'lg';
}

export function ServiceIcon({ iconType, iconValue, iconStyle, name, size = 'md' }: ServiceIconProps) {
  const sizeClass =
    size === 'sm' ? 'w-9 h-9 text-sm' : size === 'lg' ? 'w-12 h-12 text-lg' : 'w-11 h-11 text-base';
  const iconDim = size === 'sm' ? 18 : size === 'lg' ? 24 : 20;

  const bg = iconStyle?.bg_color || 'rgba(56, 189, 248, 0.14)';
  const radius = iconStyle?.border_radius !== undefined ? `${iconStyle.border_radius}px` : '14px';
  const padding = iconStyle?.padding !== undefined ? `${iconStyle.padding}px` : undefined;

  const style: React.CSSProperties = {
    background: bg,
    borderRadius: radius,
    padding,
  };

  if (iconType === 'text') {
    const label = (iconValue || name || 'XM').slice(0, 3);
    return (
      <div
        className={`${sizeClass} shrink-0 flex items-center justify-center font-semibold tracking-tight select-none border border-white/15`}
        style={style}
      >
        {label}
      </div>
    );
  }

  if ((iconType === 'upload' || iconType === 'favicon' || iconType === 'library') && iconValue) {
    const filterClass =
      iconStyle?.dark_mode_filter === 'invert'
        ? 'dark:invert'
        : iconStyle?.dark_mode_filter === 'brighten'
          ? 'dark:brightness-125'
          : '';
    const wrapperBg = iconStyle?.dark_mode_filter === 'light-badge' ? 'rgba(255,255,255,0.9)' : bg;
    return (
      <div
        className={`${sizeClass} shrink-0 flex items-center justify-center overflow-hidden border border-white/15`}
        style={{ ...style, background: wrapperBg }}
      >
        <img
          src={iconValue}
          alt={name}
          className={`w-7 h-7 object-contain ${filterClass}`}
          loading="lazy"
        />
      </div>
    );
  }

  const IconComp = LUCIDE_ICON_MAP[iconValue] || Globe;
  return (
    <div
      className={`${sizeClass} shrink-0 flex items-center justify-center border border-white/15 text-sky-400`}
      style={style}
    >
      <IconComp size={iconDim} strokeWidth={1.8} />
    </div>
  );
}
