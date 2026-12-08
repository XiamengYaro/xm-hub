import { useState } from 'react';
import {
  DndContext,
  DragOverlay,
  PointerSensor,
  closestCorners,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from '@dnd-kit/core';
import { SortableContext, arrayMove, rectSortingStrategy } from '@dnd-kit/sortable';
import { ChevronDown, ChevronRight, FolderPlus, Pencil, Plus, Trash2 } from 'lucide-react';
import { useAppStore } from '../../stores/useAppStore';
import { useDashboardStore } from '../../stores/useDashboardStore';
import type { Group, Service } from '../../types/api';
import { ServiceCard } from '../services/ServiceCard';

interface BentoBoardProps {
  onAddService: (groupId: string) => void;
  onEditService: (service: Service) => void;
  readOnly?: boolean;
}

export function BentoBoard({ onAddService, onEditService, readOnly = false }: BentoBoardProps) {
  const activeWorkspaceId = useAppStore((s) => s.activeWorkspaceId);
  const editMode = useAppStore((s) => s.editMode);

  const groups = useDashboardStore((s) => s.groups);
  const services = useDashboardStore((s) => s.services);
  const createGroup = useDashboardStore((s) => s.createGroup);
  const updateGroup = useDashboardStore((s) => s.updateGroup);
  const deleteGroup = useDashboardStore((s) => s.deleteGroup);
  const reorderServices = useDashboardStore((s) => s.reorderServices);

  const [activeDragService, setActiveDragService] = useState<Service | null>(null);
  const [newGroupName, setNewGroupName] = useState('');
  const [addingGroup, setAddingGroup] = useState(false);

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: { distance: 6 },
    })
  );

  const workspaceGroups = groups
    .filter((g) => g.workspace_id === activeWorkspaceId)
    .sort((a, b) => a.sort_order - b.sort_order);

  const handleDragStart = (event: DragStartEvent) => {
    const svc = services.find((s) => s.id === String(event.active.id));
    setActiveDragService(svc || null);
  };

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveDragService(null);
    const { active, over } = event;
    if (!over) return;

    const activeId = String(active.id);
    const overId = String(over.id);
    if (activeId === overId) return;

    const dragged = services.find((s) => s.id === activeId);
    if (!dragged) return;

    const overService = services.find((s) => s.id === overId);
    const overGroup = workspaceGroups.find((g) => g.id === overId);

    const sourceGroupId = dragged.group_id;
    const targetGroupId = overService ? overService.group_id : overGroup?.id;
    if (!targetGroupId) return;

    let updatedServices = [...services];

    if (sourceGroupId === targetGroupId) {
      const groupItems = updatedServices
        .filter((s) => s.group_id === sourceGroupId)
        .sort((a, b) => a.sort_order - b.sort_order);
      const oldIdx = groupItems.findIndex((s) => s.id === activeId);
      const newIdx = overService
        ? groupItems.findIndex((s) => s.id === overId)
        : groupItems.length - 1;
      if (oldIdx === -1 || newIdx === -1 || oldIdx === newIdx) return;

      const moved = arrayMove(groupItems, oldIdx, newIdx).map((s, idx) => ({
        ...s,
        sort_order: idx,
      }));
      const movedMap = new Map(moved.map((s) => [s.id, s]));
      updatedServices = updatedServices.map((s) => movedMap.get(s.id) || s);

      const payload = moved.map((s) => ({
        id: s.id,
        group_id: s.group_id,
        sort_order: s.sort_order,
      }));
      void reorderServices(updatedServices, payload);
      return;
    }

    // Cross-group move
    const srcItems = updatedServices
      .filter((s) => s.group_id === sourceGroupId && s.id !== activeId)
      .sort((a, b) => a.sort_order - b.sort_order)
      .map((s, idx) => ({ ...s, sort_order: idx }));

    const dstItems = updatedServices
      .filter((s) => s.group_id === targetGroupId)
      .sort((a, b) => a.sort_order - b.sort_order);

    const movedCard: Service = { ...dragged, group_id: targetGroupId };
    const insertIdx = overService
      ? Math.max(
          0,
          dstItems.findIndex((s) => s.id === overId)
        )
      : dstItems.length;
    dstItems.splice(insertIdx, 0, movedCard);
    const normalizedDst = dstItems.map((s, idx) => ({ ...s, sort_order: idx }));

    const changedMap = new Map([...srcItems, ...normalizedDst].map((s) => [s.id, s]));
    updatedServices = updatedServices.map((s) => changedMap.get(s.id) || s);

    const payload = [...srcItems, ...normalizedDst].map((s) => ({
      id: s.id,
      group_id: s.group_id,
      sort_order: s.sort_order,
    }));
    void reorderServices(updatedServices, payload);
  };

  const handleCreateGroup = async () => {
    const trimmed = newGroupName.trim();
    if (!trimmed || !activeWorkspaceId) return;
    await createGroup(activeWorkspaceId, trimmed);
    setNewGroupName('');
    setAddingGroup(false);
  };

  return (
    <main className="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 pb-16 pt-3 space-y-6">
      <DndContext
        sensors={sensors}
        collisionDetection={closestCorners}
        onDragStart={handleDragStart}
        onDragEnd={handleDragEnd}
      >
        {workspaceGroups.map((group) => {
          const groupServices = services
            .filter((s) => s.group_id === group.id)
            .sort((a, b) => a.sort_order - b.sort_order);

          return (
              <GroupSection
              key={group.id}
              group={group}
              services={groupServices}
              editMode={readOnly ? false : editMode}
              readOnly={readOnly}
              onToggleCollapse={() =>
                void updateGroup(group.id, group.name, !group.collapsed, group.sort_order)
              }
              onRename={() => {
                const next = window.prompt('重命名分组', group.name)?.trim();
                if (next && next !== group.name) {
                  void updateGroup(group.id, next, group.collapsed, group.sort_order);
                }
              }}
              onDelete={() => {
                if (window.confirm(`确定删除分组「${group.name}」及其中的所有卡片？`)) {
                  void deleteGroup(group.id);
                }
              }}
              onAddService={() => onAddService(group.id)}
              onEditService={onEditService}
            />
          );
        })}

        <DragOverlay>
          {activeDragService ? (
            <div className="opacity-90 scale-[1.02]">
              <ServiceCard service={activeDragService} onEdit={() => {}} isOverlay />
            </div>
          ) : null}
        </DragOverlay>
      </DndContext>

      {/* Add Group Trigger */}
      {!readOnly && (
        <div className="pt-2">
        {addingGroup ? (
          <div className="inline-flex items-center gap-2 glass-panel px-3 py-2">
            <input
              autoFocus
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') void handleCreateGroup();
                if (e.key === 'Escape') setAddingGroup(false);
              }}
              placeholder="输入分组名称..."
              className="px-2.5 py-1 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)] focus:outline-none focus:border-sky-400"
            />
            <button
              onClick={() => void handleCreateGroup()}
              className="px-3 py-1 rounded-lg text-xs bg-sky-500 text-slate-950 font-medium cursor-pointer"
            >
              创建
            </button>
            <button
              onClick={() => setAddingGroup(false)}
              className="px-2 py-1 rounded-lg text-xs text-[var(--text-secondary)] cursor-pointer"
            >
              取消
            </button>
          </div>
        ) : (
          <button
            onClick={() => setAddingGroup(true)}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-medium bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition cursor-pointer"
          >
            <FolderPlus size={14} />
            <span>新建分组</span>
          </button>
        )}
      </div>
      )}
    </main>
  );
}

interface GroupSectionProps {
  group: Group;
  services: Service[];
  editMode: boolean;
  readOnly?: boolean;
  onToggleCollapse: () => void;
  onRename: () => void;
  onDelete: () => void;
  onAddService: () => void;
  onEditService: (service: Service) => void;
}

function GroupSection({
  group,
  services,
  editMode,
  readOnly = false,
  onToggleCollapse,
  onRename,
  onDelete,
  onAddService,
  onEditService,
}: GroupSectionProps) {
  const { setNodeRef, isOver } = useDroppable({
    id: group.id,
    data: { type: 'group', groupId: group.id },
  });

  return (
    <section
      ref={setNodeRef}
      className={`rounded-2xl transition ${isOver && editMode ? 'ring-2 ring-sky-400/45 p-1' : ''}`}
    >
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center gap-2">
          <button
            onClick={onToggleCollapse}
            className="flex items-center gap-1.5 text-sm font-semibold tracking-tight text-[var(--text-primary)] hover:text-sky-400 transition cursor-pointer"
          >
            {group.collapsed ? <ChevronRight size={15} /> : <ChevronDown size={15} />}
            <span>{group.name}</span>
            <span className="text-xs font-normal text-[var(--text-muted)] tabular-nums">
              ({services.length})
            </span>
          </button>

          {editMode && (
            <div className="flex items-center gap-1 ml-1">
              <button
                onClick={onRename}
                className="p-1 rounded-lg hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] cursor-pointer"
                title="重命名分组"
              >
                <Pencil size={12} />
              </button>
              <button
                onClick={onDelete}
                className="p-1 rounded-lg hover:bg-rose-500/20 text-rose-400 cursor-pointer"
                title="删除分组"
              >
                <Trash2 size={12} />
              </button>
            </div>
          )}
        </div>

        {!readOnly && (
          <button
            onClick={onAddService}
            className="px-2.5 py-1 rounded-xl text-xs bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] flex items-center gap-1 transition cursor-pointer"
          >
            <Plus size={13} />
            <span>添加卡片</span>
          </button>
        )}
      </div>

      {!group.collapsed && (
        <SortableContext items={services.map((s) => s.id)} strategy={rectSortingStrategy}>
          {services.length > 0 ? (
            <div className="bento-grid">
              {services.map((svc) => (
                <ServiceCard key={svc.id} service={svc} onEdit={onEditService} readOnly={readOnly} />
              ))}
            </div>
          ) : !readOnly ? (
            <div
              onClick={onAddService}
              className="glass-panel p-6 text-center text-xs text-[var(--text-muted)] border-dashed cursor-pointer hover:border-sky-400/40"
            >
              该分组暂无卡片，点击添加服务或从主机抽屉一键纳管 Docker 容器
            </div>
          ) : null}
        </SortableContext>
      )}
    </section>
  );
}
