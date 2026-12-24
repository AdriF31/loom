import React, { useEffect, useState } from 'react';
import { FolderPlus, X } from 'lucide-react';
import type { PackManifest } from '../shared/types';

interface Props {
  open: boolean;
  packs: PackManifest[];
  initialPackId?: string;
  onClose: () => void;
  onCreate: (payload: { name: string; pack_id: string; description: string; goal: string; autonomy: string; auto_plan_backlog: boolean }) => Promise<void>;
}

function previewSlug(name: string) {
  return (
    name
      .toLowerCase()
      .trim()
      .replace(/[\s_]+/g, '-')
      .replace(/[^a-z0-9-]+/g, '-')
      .replace(/^-+|-+$/g, '') || 'my-project'
  );
}

export const ProjectModal: React.FC<Props> = ({ open, packs, initialPackId, onClose, onCreate }) => {
  const [name, setName] = useState('');
  const [packId, setPackId] = useState(initialPackId || packs[0]?.id || 'software-engineering');
  const [description, setDescription] = useState('');
  const [goal, setGoal] = useState('');
  const [autonomy, setAutonomy] = useState<'full' | 'smart-intake' | 'checkpoint-design'>('full');
  const [autoPlanBacklog, setAutoPlanBacklog] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (initialPackId) setPackId(initialPackId);
  }, [initialPackId]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && open) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  if (!open) return null;

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    setSubmitting(true);
    setError(null);
    try {
      await onCreate({
        name: name.trim(),
        pack_id: packId,
        description: description.trim(),
        goal: goal.trim(),
        autonomy,
        auto_plan_backlog: autoPlanBacklog,
      });
      setName('');
      setDescription('');
      setGoal('');
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create project');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center px-4"
      style={{ background: 'rgba(0,0,0,0.6)', backdropFilter: 'blur(4px)' }}
      onClick={onClose}
    >
      <form
        onSubmit={submit}
        onClick={(e) => e.stopPropagation()}
        className="surface w-full max-w-xl rounded-2xl p-6 space-y-4 shadow-2xl"
      >
        <div className="flex items-start justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <div
              className="w-9 h-9 rounded-xl flex items-center justify-center"
              style={{ background: 'var(--accent-soft)', color: 'var(--accent)' }}
            >
              <FolderPlus className="w-5 h-5" />
            </div>
            <div>
              <h2 className="font-display text-lg font-semibold">New Project</h2>
              <p className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>
                ~/loom-projects/{previewSlug(name)}/
              </p>
            </div>
          </div>
          <button
            type="button"
            aria-label="Close modal"
            onClick={onClose}
            className="p-1.5 rounded-lg surface-2 hover:opacity-80"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <label className="block space-y-1">
          <span className="text-xs font-medium">Project Name</span>
          <input
            autoFocus
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="e.g. Coffee Roaster Launch"
            className="w-full rounded-xl px-3 py-2 text-sm surface-2 focus:outline-none focus:ring-2"
          />
        </label>

        <div className="space-y-1.5">
          <span className="text-xs font-medium">Preset / Domain Pack</span>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
            {packs.map((p) => {
              const active = packId === p.id;
              return (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => setPackId(p.id)}
                  className="text-left rounded-xl p-3 transition"
                  style={{
                    background: active ? 'var(--accent-soft)' : 'var(--surface-2)',
                    border: `1px solid ${active ? 'var(--accent)' : 'var(--border)'}`,
                  }}
                >
                  <div className="text-xs font-semibold">{p.title}</div>
                  <div className="text-[11px] mt-0.5 line-clamp-2" style={{ color: 'var(--text-muted)' }}>
                    {p.description}
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        <label className="block space-y-1">
          <span className="text-xs font-medium">Purpose / Description</span>
          <textarea
            rows={2}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="What is this project about and who is it for?"
            className="w-full rounded-xl px-3 py-2 text-sm surface-2 focus:outline-none focus:ring-2"
          />
        </label>

        <div className="space-y-1.5">
          <span className="text-xs font-medium">Autonomy Mode</span>
          <div className="grid grid-cols-3 gap-2">
            {(
              [
                { id: 'full', title: 'Full Auto', desc: 'Skips human_pick; stops only at final signoff.' },
                { id: 'smart-intake', title: 'Smart Intake', desc: 'Assumes defaults & records DEC-001.' },
                { id: 'checkpoint-design', title: 'Pick Design', desc: 'Pauses at Variant Explorer.' },
              ] as const
            ).map((m) => {
              const active = autonomy === m.id;
              return (
                <button
                  key={m.id}
                  type="button"
                  onClick={() => setAutonomy(m.id)}
                  className="text-left rounded-xl p-2.5 transition"
                  style={{
                    background: active ? 'var(--accent-soft)' : 'var(--surface-2)',
                    border: `1px solid ${active ? 'var(--accent)' : 'var(--border)'}`,
                  }}
                >
                  <div className="text-[11px] font-semibold">{m.title}</div>
                  <div className="text-[10px] mt-0.5 leading-snug" style={{ color: 'var(--text-muted)' }}>
                    {m.desc}
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        <div className="space-y-1.5">
          <span className="text-xs font-medium">Execution Scope</span>
          <div className="grid grid-cols-2 gap-2">
            {(
              [
                { id: true, title: 'Full Project (auto-plan)', desc: 'Auto-creates BACKLOG.md & launches BL-### missions.' },
                { id: false, title: 'Single Mission', desc: 'Runs 1 initial mission directly (saves 1 planner call).' },
              ] as const
            ).map((opt) => {
              const active = autoPlanBacklog === opt.id;
              return (
                <button
                  key={String(opt.id)}
                  type="button"
                  onClick={() => setAutoPlanBacklog(opt.id)}
                  className="text-left rounded-xl p-2.5 transition"
                  style={{
                    background: active ? 'var(--accent-soft)' : 'var(--surface-2)',
                    border: `1px solid ${active ? 'var(--accent)' : 'var(--border)'}`,
                  }}
                >
                  <div className="text-[11px] font-semibold">{opt.title}</div>
                  <div className="text-[10px] mt-0.5 leading-snug" style={{ color: 'var(--text-muted)' }}>
                    {opt.desc}
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        <label className="block space-y-1">
          <span className="text-xs font-medium">Main Goal</span>
          <textarea
            rows={2}
            required
            value={goal}
            onChange={(e) => setGoal(e.target.value)}
            placeholder="What concrete outcome should this project achieve?"
            className="w-full rounded-xl px-3 py-2 text-sm surface-2 focus:outline-none focus:ring-2"
          />
        </label>

        {error && (
          <div
            className="rounded-xl px-3 py-2 text-xs font-mono"
            style={{ background: 'rgba(244,63,94,0.12)', color: 'var(--signal-err)' }}
          >
            {error}
          </div>
        )}

        <div className="flex justify-end gap-2 pt-1">
          <button
            type="button"
            onClick={onClose}
            className="px-3.5 py-2 rounded-lg text-xs font-medium surface-2"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={submitting}
            className="px-4 py-2 rounded-lg text-xs font-semibold text-white transition active:scale-95 disabled:opacity-60"
            style={{ background: 'var(--accent)' }}
          >
            {submitting ? 'Creating…' : 'Create Project'}
          </button>
        </div>
      </form>
    </div>
  );
};
