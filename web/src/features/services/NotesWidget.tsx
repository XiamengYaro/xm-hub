import { useState } from 'react';
import { Check, Edit3, StickyNote } from 'lucide-react';
import { useAppStore } from '../../stores/useAppStore';
import { useDashboardStore } from '../../stores/useDashboardStore';
import type { Service } from '../../types/api';

export function NotesWidget({ service, readOnly = false }: { service: Service; readOnly?: boolean }) {
  const editMode = useAppStore((s) => s.editMode);
  const updateService = useDashboardStore((s) => s.updateService);

  const initialText =
    typeof service.widget_config?.content === 'string' ? service.widget_config.content : '';
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(initialText);
  const [saving, setSaving] = useState(false);

  const save = async () => {
    setSaving(true);
    try {
      await updateService(service.id, {
        widget_config: { ...(service.widget_config || {}), content: draft },
      });
      setEditing(false);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="h-full w-full p-3.5 flex flex-col justify-between gap-2 select-text">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <StickyNote size={14} style={{ color: 'var(--accent)' }} className="shrink-0" />
          <span className="text-xs font-semibold truncate">{service.name || '备忘录'}</span>
        </div>
        {!readOnly && !editMode && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              if (editing) {
                void save();
              } else {
                setDraft(initialText);
                setEditing(true);
              }
            }}
            disabled={saving}
            className="p-1 rounded-lg hover:bg-[var(--surface-pill)] text-[var(--text-secondary)]"
            title={editing ? '保存' : '编辑便签'}
          >
            {editing ? <Check size={13} className="text-emerald-400" /> : <Edit3 size={12} />}
          </button>
        )}
      </div>

      {editing ? (
        <textarea
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onClick={(e) => e.stopPropagation()}
          placeholder="记录运维备忘、端口分配、账号提示..."
          className="flex-1 w-full resize-none rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)] p-2 text-xs leading-relaxed focus:outline-none"
        />
      ) : (
        <div className="flex-1 overflow-y-auto text-xs leading-relaxed text-[var(--text-secondary)] whitespace-pre-wrap break-words">
          {initialText || '点击右上角编辑按钮添加运维备忘...'}
        </div>
      )}
    </div>
  );
}
