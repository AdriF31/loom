import React, { useEffect, useMemo, useState } from 'react';
import { Maximize2, RefreshCw, X } from 'lucide-react';
import { loomApi } from '../shared/api';
import { MarkdownView } from '../shared/MarkdownView';
import type { NoteIndex } from '../shared/types';

interface Props {
  notes: NoteIndex[];
  liveMode?: boolean;
  onReindex: () => void;
}

const typeColor: Record<string, string> = {
  mission: '#7c5cfc',
  spec: '#38bdf8',
  brief: '#f59e0b',
  decision: '#22c55e',
  research: '#a78bfa',
  competitor: '#f43f5e',
};

export const VaultGraph: React.FC<Props> = ({ notes: rawNotes, liveMode, onReindex }) => {
  const notes = useMemo(
    () => rawNotes.filter((n) => !n.path.toLowerCase().includes('/90-templates/')),
    [rawNotes],
  );
  const [activeId, setActiveId] = useState<string>(notes[0]?.note_id ?? '');
  const [content, setContent] = useState<string>('');
  const [loadingNote, setLoadingNote] = useState(false);
  const [rawMode, setRawMode] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setFullscreen(false);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const edges = useMemo(() => {
    const known = new Set(notes.map((n) => n.note_id));
    const projectHub = notes.find((n) => n.note_id.startsWith('PRJ-') || n.path.toLowerCase().endsWith('/project.md'));
    const seen = new Set<string>();
    const out: { from: string; to: string; dashed: boolean }[] = [];
    const add = (from: string, to: string, dashed: boolean) => {
      if (!from || !to || from === to || !known.has(from) || !known.has(to)) return;
      const key = from < to ? `${from}|${to}` : `${to}|${from}`;
      if (seen.has(key)) return;
      seen.add(key);
      out.push({ from, to, dashed });
    };
    notes.forEach((n) => {
      (n.links ?? []).forEach((t) => add(n.note_id, t, false));
    });
    notes.forEach((n) => {
      if (n.mission_id && known.has(n.mission_id)) {
        add(n.note_id, n.mission_id, true);
      } else if (projectHub && n.note_id !== projectHub.note_id) {
        // Connect orphan mission notes (e.g. MSN-...-BRIEF) to the project root so nothing floats unlinked.
        const hasAny = out.some((e) => e.from === n.note_id || e.to === n.note_id);
        if (!hasAny) add(n.note_id, projectHub.note_id, true);
      }
    });
    return out;
  }, [notes]);

  const layout = useMemo(() => {
    const cx = 320;
    const cy = 190;
    const r = Math.min(135, 60 + notes.length * 14);
    const pos = new Map<string, { x: number; y: number }>();
    const hub = notes.find((n) => n.note_id.startsWith('PRJ-') || n.path.toLowerCase().endsWith('/project.md')) ?? notes[0];
    if (hub) pos.set(hub.note_id, { x: cx, y: cy });
    const rest = notes.filter((n) => n.note_id !== hub?.note_id);
    rest.forEach((n, i) => {
      const angle = (i / Math.max(1, rest.length)) * Math.PI * 2 - Math.PI / 2;
      pos.set(n.note_id, {
        x: cx + Math.cos(angle) * r,
        y: cy + Math.sin(angle) * r,
      });
    });
    return pos;
  }, [notes]);

  const activeNote = notes.find((n) => n.note_id === activeId) ?? notes[0];
  useEffect(() => {
    if (!liveMode || !activeNote?.path) {
      setContent('');
      return;
    }
    setLoadingNote(true);
    loomApi
      .vaultNoteContent(activeNote.path)
      .then((res) => setContent(res.content))
      .catch(() => setContent(''))
      .finally(() => setLoadingNote(false));
  }, [liveMode, activeNote?.path]);
  const oneHop = useMemo(() => {
    const set = new Set<string>();
    if (!activeNote) return set;
    set.add(activeNote.note_id);
    edges.forEach((e) => {
      if (e.from === activeNote.note_id) set.add(e.to);
      if (e.to === activeNote.note_id) set.add(e.from);
    });
    return set;
  }, [activeNote, edges]);

  return (
    <div className="space-y-4">
      <div className="surface rounded-2xl p-5">
        <div className="flex items-center justify-between gap-2 mb-4">
          <div>
            <h2 className="font-display text-lg font-semibold">Obsidian Knowledge Graph</h2>
            <p className="text-xs mt-0.5" style={{ color: 'var(--text-muted)' }}>
              Click any node to highlight its 1-hop neighborhood · Solid: [[wikilink]] · Dashed: project/mission link.
            </p>
          </div>
          <button
            onClick={onReindex}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium surface-2 hover:opacity-85"
          >
            <RefreshCw className="w-3.5 h-3.5" /> Re-index
          </button>
        </div>

        <svg viewBox="0 0 640 380" className="w-full h-auto rounded-xl surface-2">
          {edges.map((e) => {
            const a = layout.get(e.from);
            const b = layout.get(e.to);
            if (!a || !b) return null;
            const hi = activeNote && (e.from === activeNote.note_id || e.to === activeNote.note_id);
            return (
              <line
                key={`${e.from}-${e.to}`}
                x1={a.x}
                y1={a.y}
                x2={b.x}
                y2={b.y}
                stroke={hi ? 'var(--accent)' : 'rgba(148,163,184,0.28)'}
                strokeWidth={hi ? 2.2 : 1.2}
                strokeDasharray={e.dashed ? '5 4' : undefined}
              />
            );
          })}
          {notes.map((n) => {
            const p = layout.get(n.note_id);
            if (!p) return null;
            const col = typeColor[n.type] ?? '#94a3b8';
            const inHop = oneHop.has(n.note_id);
            const isActive = activeNote?.note_id === n.note_id;
            return (
              <g
                key={n.note_id}
                transform={`translate(${p.x}, ${p.y})`}
                onClick={() => setActiveId(n.note_id)}
                className="cursor-pointer"
                opacity={inHop ? 1 : 0.35}
              >
                <circle
                  r={isActive ? 22 : 16}
                  fill={col}
                  fillOpacity={0.22}
                  stroke={col}
                  strokeWidth={isActive ? 3 : 1.8}
                />
                <text
                  y={32}
                  textAnchor="middle"
                  fontSize="11"
                  fontFamily="JetBrains Mono, monospace"
                  fill="currentColor"
                >
                  {n.note_id}
                </text>
              </g>
            );
          })}
        </svg>
      </div>

      <div className="surface rounded-2xl p-6 sm:p-8 space-y-5">
        <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-4 border-b pb-4" style={{ borderColor: 'var(--border)' }}>
          <div className="min-w-0">
            <div className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>
              Selected Note
            </div>
            {activeNote ? (
              <>
                <div className="flex flex-wrap items-center gap-2.5 mt-1.5">
                  <span
                    className="w-3 h-3 rounded-full shrink-0"
                    style={{ background: typeColor[activeNote.type] ?? '#94a3b8' }}
                  />
                  <h3 className="font-display text-xl font-bold">{activeNote.note_id}</h3>
                  <span className="text-xs font-mono px-2.5 py-0.5 rounded-full surface-2">
                    {activeNote.type || 'note'}
                  </span>
                </div>
                <p className="text-sm mt-2 leading-relaxed max-w-3xl" style={{ color: 'var(--text-muted)' }}>
                  {activeNote.summary}
                </p>
                <div className="text-xs font-mono mt-1.5 truncate" style={{ color: 'var(--text-muted)' }}>
                  {activeNote.path}
                </div>
              </>
            ) : (
              <p className="text-sm mt-2" style={{ color: 'var(--text-muted)' }}>
                No indexed notes yet.
              </p>
            )}
          </div>

          {liveMode && activeNote && (
            <div className="flex items-center gap-2 shrink-0">
              <div className="flex items-center gap-1 p-1 rounded-xl surface-2 text-xs">
                <button
                  onClick={() => setRawMode(false)}
                  className="px-2.5 py-1 rounded-lg font-medium transition"
                  style={{ background: !rawMode ? 'var(--accent)' : 'transparent', color: !rawMode ? '#fff' : 'var(--text-muted)' }}
                >
                  Preview
                </button>
                <button
                  onClick={() => setRawMode(true)}
                  className="px-2.5 py-1 rounded-lg font-medium transition"
                  style={{ background: rawMode ? 'var(--accent)' : 'transparent', color: rawMode ? '#fff' : 'var(--text-muted)' }}
                >
                  Raw
                </button>
              </div>
              <button
                aria-label="Open note fullscreen"
                title="Fullscreen reader"
                onClick={() => setFullscreen(true)}
                className="p-2 rounded-xl surface-2 hover:opacity-80 transition"
              >
                <Maximize2 className="w-4 h-4" />
              </button>
            </div>
          )}
        </div>

        <div>
          <div className="text-xs font-medium mb-2" style={{ color: 'var(--text-muted)' }}>
            1-Hop Context Slice ({oneHop.size})
          </div>
          <div className="flex flex-wrap gap-1.5">
            {[...oneHop].map((id) => (
              <button
                key={id}
                onClick={() => setActiveId(id)}
                className="px-2.5 py-1 rounded-lg text-xs font-mono surface-2 hover:opacity-80"
              >
                [[{id}]]
              </button>
            ))}
          </div>
        </div>

        {liveMode && activeNote && (
          <div className="border-t pt-5" style={{ borderColor: 'var(--border)' }}>
            {loadingNote ? (
              <div className="text-sm font-mono py-6" style={{ color: 'var(--text-muted)' }}>
                Loading note…
              </div>
            ) : !content ? (
              <div className="text-sm font-mono py-6" style={{ color: 'var(--text-muted)' }}>
                No content loaded.
              </div>
            ) : rawMode ? (
              <pre className="surface-2 rounded-2xl p-5 text-xs font-mono whitespace-pre-wrap overflow-x-auto leading-relaxed max-h-[65vh] overflow-y-auto">
                {content}
              </pre>
            ) : (
              <div className="max-w-3xl">
                <MarkdownView content={content} comfortable />
              </div>
            )}
          </div>
        )}
      </div>

      {fullscreen && activeNote && (
        <div
          className="fixed inset-0 z-50 flex flex-col"
          style={{ background: 'rgba(6,8,12,0.92)', backdropFilter: 'blur(6px)' }}
          onClick={() => setFullscreen(false)}
        >
          <div
            className="flex items-center justify-between gap-3 px-6 h-14 border-b shrink-0"
            style={{ background: 'var(--surface)', borderColor: 'var(--border)' }}
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="font-display text-sm font-semibold truncate">{activeNote.note_id}</span>
              <span className="text-xs font-mono truncate" style={{ color: 'var(--text-muted)' }}>{activeNote.path}</span>
            </div>
            <button
              aria-label="Close fullscreen reader"
              onClick={() => setFullscreen(false)}
              className="p-1.5 rounded-lg surface-2 hover:opacity-80"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
          <div className="flex-1 overflow-y-auto p-6 sm:p-10" onClick={(e) => e.stopPropagation()}>
            <div className="max-w-3xl mx-auto surface rounded-2xl p-8 sm:p-10">
              {rawMode ? (
                <pre className="text-xs font-mono whitespace-pre-wrap leading-relaxed">{content}</pre>
              ) : (
                <MarkdownView content={content} comfortable />
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
