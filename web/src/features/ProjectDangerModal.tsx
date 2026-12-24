import React, { useEffect, useState } from 'react';
import { AlertTriangle, Trash2, X } from 'lucide-react';
import type { Project } from '../shared/types';

interface Props {
  open: boolean;
  project: Project | null;
  onClose: () => void;
  onConfirm: (projectId: string, mode: 'remove' | 'purge', confirmName: string) => Promise<void>;
}

export const ProjectDangerModal: React.FC<Props> = ({ open, project, onClose, onConfirm }) => {
  const [mode, setMode] = useState<'remove' | 'purge'>('remove');
  const [typed, setTyped] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      setMode('remove');
      setTyped('');
      setError(null);
    }
  }, [open]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && open) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  if (!open || !project) return null;

  const matched = typed.trim() === project.name;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!matched) return;
    setSubmitting(true);
    setError(null);
    try {
      await onConfirm(project.id, mode, typed.trim());
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete project');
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
        onSubmit={handleSubmit}
        onClick={(e) => e.stopPropagation()}
        className="surface w-full max-w-md rounded-2xl p-6 space-y-4 shadow-2xl"
      >
        <div className="flex items-start justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <div
              className="w-9 h-9 rounded-xl flex items-center justify-center"
              style={{
                background: mode === 'purge' ? 'rgba(244,63,94,0.16)' : 'rgba(245,158,11,0.16)',
                color: mode === 'purge' ? 'var(--signal-err)' : 'var(--signal-warn)',
              }}
            >
              {mode === 'purge' ? <AlertTriangle className="w-5 h-5" /> : <Trash2 className="w-5 h-5" />}
            </div>
            <div>
              <h2 className="font-display text-base font-semibold">Manage Project</h2>
              <p className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>
                {project.name}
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

        <div className="grid grid-cols-2 gap-2">
          <button
            type="button"
            onClick={() => setMode('remove')}
            className="text-left rounded-xl p-3 transition"
            style={{
              background: mode === 'remove' ? 'rgba(245,158,11,0.12)' : 'var(--surface-2)',
              border: `1px solid ${mode === 'remove' ? 'var(--signal-warn)' : 'var(--border)'}`,
            }}
          >
            <div className="text-xs font-semibold">Remove</div>
            <div className="text-[11px] mt-0.5" style={{ color: 'var(--text-muted)' }}>
              Unlink from Loom. Files & artifacts stay on disk.
            </div>
          </button>
          <button
            type="button"
            onClick={() => setMode('purge')}
            className="text-left rounded-xl p-3 transition"
            style={{
              background: mode === 'purge' ? 'rgba(244,63,94,0.14)' : 'var(--surface-2)',
              border: `1px solid ${mode === 'purge' ? 'var(--signal-err)' : 'var(--border)'}`,
            }}
          >
            <div className="text-xs font-semibold">Purge</div>
            <div className="text-[11px] mt-0.5" style={{ color: 'var(--text-muted)' }}>
              Delete from Loom and erase folder permanently.
            </div>
          </button>
        </div>

        <div className="rounded-xl p-3 text-xs font-mono break-all surface-2" style={{ color: 'var(--text-muted)' }}>
          {mode === 'purge' ? 'Will delete: ' : 'Will keep on disk: '}
          {project.dir_path}
        </div>

        <label className="block space-y-1.5">
          <span className="text-xs">
            Type <span className="font-mono font-semibold">{project.name}</span> to confirm:
          </span>
          <input
            autoFocus
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            placeholder={project.name}
            className="w-full rounded-xl px-3 py-2 text-sm font-mono surface-2 focus:outline-none focus:ring-2"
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
            disabled={!matched || submitting}
            className="px-4 py-2 rounded-lg text-xs font-semibold text-white transition active:scale-95 disabled:opacity-40"
            style={{
              background: mode === 'purge' ? 'var(--signal-err)' : 'var(--signal-warn)',
            }}
          >
            {submitting ? 'Working…' : mode === 'purge' ? 'Purge Forever' : 'Remove Project'}
          </button>
        </div>
      </form>
    </div>
  );
};
