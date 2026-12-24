import React, { useEffect, useState } from 'react';
import { Command, FolderPlus, Plus, Search } from 'lucide-react';
import type { PackManifest, Project, ViewKey } from '../shared/types';

interface Props {
  open: boolean;
  onClose: () => void;
  packs: PackManifest[];
  activeProject: Project | null;
  onNavigate: (view: ViewKey) => void;
  onOpenNewProject: () => void;
  onCreateMission: (title: string, packId: string, goal: string) => void;
}

export const CommandPalette: React.FC<Props> = ({
  open,
  onClose,
  packs,
  activeProject,
  onNavigate,
  onOpenNewProject,
  onCreateMission,
}) => {
  const [query, setQuery] = useState('');
  const [creating, setCreating] = useState(false);
  const [title, setTitle] = useState('');
  const [packId, setPackId] = useState(activeProject?.pack_id ?? packs[0]?.id ?? 'software-engineering');
  const [goal, setGoal] = useState('');

  useEffect(() => {
    if (activeProject) setPackId(activeProject.pack_id);
  }, [activeProject]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && open) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  if (!open) return null;

  const actions: { label: string; hint: string; icon: 'cmd' | 'proj' | 'plus'; run: () => void }[] = ([
    { label: 'New Project…', hint: 'Create under ~/loom-projects/', icon: 'proj' as const, run: () => { onClose(); onOpenNewProject(); } },
    { label: 'New Mission…', hint: activeProject ? `Inside ${activeProject.name}` : 'Launch from a Domain Pack', icon: 'plus' as const, run: () => setCreating(true) },
    { label: 'Mission Canvas', hint: 'DAG workflow view', icon: 'cmd' as const, run: () => { onNavigate('canvas'); onClose(); } },
    { label: 'Agent Relay Map', hint: 'Interactive handoff flow', icon: 'cmd' as const, run: () => { onNavigate('flow'); onClose(); } },
    { label: 'Variant Explorer', hint: 'Compare interactive UI directions', icon: 'cmd' as const, run: () => { onNavigate('variants'); onClose(); } },
    { label: 'Obsidian Vault Graph', hint: '1-hop memory graph', icon: 'cmd' as const, run: () => { onNavigate('vault'); onClose(); } },
    { label: 'Project Outputs', hint: 'Design, docs & code deliverables', icon: 'cmd' as const, run: () => { onNavigate('outputs'); onClose(); } },
    { label: 'Efficiency Telemetry', hint: '0-token & session metrics', icon: 'cmd' as const, run: () => { onNavigate('telemetry'); onClose(); } },
  ]).filter((a) => a.label.toLowerCase().includes(query.toLowerCase()));

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center pt-[12vh] px-4"
      style={{ background: 'rgba(0,0,0,0.55)', backdropFilter: 'blur(4px)' }}
      onClick={onClose}
    >
      <div
        className="surface w-full max-w-lg rounded-2xl overflow-hidden shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {!creating ? (
          <>
            <div className="flex items-center gap-2.5 px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
              <Search className="w-4 h-4" style={{ color: 'var(--text-muted)' }} />
              <input
                autoFocus
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Jump to view, create project, or launch mission…"
                className="w-full bg-transparent text-sm focus:outline-none"
              />
              <span className="text-[10px] font-mono px-1.5 py-0.5 rounded surface-2">ESC</span>
            </div>
            <div className="p-2 max-h-72 overflow-y-auto">
              {actions.map((a) => (
                <button
                  key={a.label}
                  onClick={a.run}
                  className="w-full flex items-center justify-between px-3 py-2.5 rounded-xl text-left text-sm hover:bg-white/5 transition"
                >
                  <span className="inline-flex items-center gap-2">
                    {a.icon === 'proj' ? (
                      <FolderPlus className="w-4 h-4" style={{ color: 'var(--accent)' }} />
                    ) : a.icon === 'plus' ? (
                      <Plus className="w-4 h-4" style={{ color: 'var(--accent)' }} />
                    ) : (
                      <Command className="w-4 h-4" style={{ color: 'var(--text-muted)' }} />
                    )}
                    {a.label}
                  </span>
                  <span className="text-xs" style={{ color: 'var(--text-muted)' }}>{a.hint}</span>
                </button>
              ))}
            </div>
          </>
        ) : (
          <form
            className="p-5 space-y-3"
            onSubmit={(e) => {
              e.preventDefault();
              if (!title.trim() || !goal.trim()) return;
              onCreateMission(title.trim(), packId, goal.trim());
              setTitle('');
              setGoal('');
              setCreating(false);
              onClose();
            }}
          >
            <div>
              <div className="font-display text-base font-semibold">
                {activeProject ? 'Follow-up Mission' : 'Launch New Mission'}
              </div>
              {activeProject && (
                <div className="text-xs font-mono mt-0.5 flex items-center gap-2" style={{ color: 'var(--text-muted)' }}>
                  <span>{activeProject.name}</span>
                  <span className="px-1.5 py-0.5 rounded surface-2">{activeProject.pack_id}</span>
                </div>
              )}
            </div>
            <input
              required
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder={activeProject ? 'Follow-up instruction title' : 'Mission title'}
              className="w-full rounded-xl px-3 py-2 text-sm surface-2 focus:outline-none focus:ring-2"
            />
            {!activeProject && (
              <select
                value={packId}
                onChange={(e) => setPackId(e.target.value)}
                className="w-full rounded-xl px-3 py-2 text-sm surface-2 focus:outline-none focus:ring-2"
              >
                {packs.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.title}
                  </option>
                ))}
              </select>
            )}
            <textarea
              required
              rows={3}
              value={goal}
              onChange={(e) => setGoal(e.target.value)}
              placeholder="Describe the goal and key constraints…"
              className="w-full rounded-xl px-3 py-2 text-sm surface-2 focus:outline-none focus:ring-2"
            />
            <div className="flex justify-end gap-2 pt-1">
              <button
                type="button"
                onClick={() => setCreating(false)}
                className="px-3 py-2 rounded-lg text-xs font-medium surface-2"
              >
                Back
              </button>
              <button
                type="submit"
                className="px-3.5 py-2 rounded-lg text-xs font-semibold text-white"
                style={{ background: 'var(--accent)' }}
              >
                Launch Mission
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
};
