import { useEffect } from 'react';
import { useAppStore } from '../../stores/useAppStore';

export function CustomStyleInjector() {
  const customCSS = useAppStore((s) => s.appearance.custom_css);
  const safeMode = useAppStore((s) => s.safeMode);

  useEffect(() => {
    const id = 'xm-custom-css';
    let styleEl = document.getElementById(id) as HTMLStyleElement | null;

    if (safeMode || !customCSS?.trim()) {
      if (styleEl) {
        styleEl.remove();
      }
      return;
    }

    if (!styleEl) {
      styleEl = document.createElement('style');
      styleEl.id = id;
      document.head.appendChild(styleEl);
    }
    styleEl.textContent = customCSS;

    return () => {
      // keep clean if unmounted
    };
  }, [customCSS, safeMode]);

  return null;
}
