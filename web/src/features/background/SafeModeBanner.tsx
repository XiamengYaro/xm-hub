import { ShieldAlert } from 'lucide-react';
import { useAppStore } from '../../stores/useAppStore';

export function SafeModeBanner() {
  const safeMode = useAppStore((s) => s.safeMode);
  const appearance = useAppStore((s) => s.appearance);
  const saveAppearance = useAppStore((s) => s.saveAppearance);
  const setAppearanceOpen = useAppStore((s) => s.setAppearanceOpen);

  if (!safeMode) return null;

  const handleClearCustom = async () => {
    await saveAppearance({
      ...appearance,
      custom_css: '',
      custom_shader: '',
      bg_preset: appearance.bg_preset === 'custom' ? 'mesh' : appearance.bg_preset,
    });
    window.location.href = window.location.pathname;
  };

  const handleExitSafeMode = () => {
    window.location.href = window.location.pathname;
  };

  return (
    <div className="relative z-50 bg-amber-500/20 border-b border-amber-400/40 px-4 py-2 text-xs text-amber-100 backdrop-blur-md">
      <div className="max-w-7xl mx-auto flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <ShieldAlert size={15} className="text-amber-300 shrink-0" />
          <span>
            安全模式已启用（<code>?safe=1</code>）：已自动跳过所有自定义 CSS 与自定义 GLSL Shader。
          </span>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={() => setAppearanceOpen(true, 'advanced')}
            className="px-2.5 py-1 rounded-lg bg-white/15 hover:bg-white/25 text-white cursor-pointer"
          >
            打开高级样式编辑
          </button>
          <button
            onClick={() => void handleClearCustom()}
            className="px-2.5 py-1 rounded-lg bg-rose-500/30 hover:bg-rose-500/45 text-rose-100 cursor-pointer"
          >
            清空自定义样式并恢复
          </button>
          <button
            onClick={handleExitSafeMode}
            className="px-2.5 py-1 rounded-lg bg-amber-400 text-slate-950 font-medium cursor-pointer"
          >
            退出安全模式
          </button>
        </div>
      </div>
    </div>
  );
}
