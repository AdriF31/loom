import React, { useEffect, useMemo, useState } from 'react';
import {
  ChevronDown,
  ChevronRight,
  Code2,
  Columns2,
  Download,
  FileText,
  Folder,
  Hand,
  Maximize2,
  Palette,
  RefreshCw,
  Search,
  X,
} from 'lucide-react';
import { loomApi } from '../shared/api';
import { MarkdownView } from '../shared/MarkdownView';
import type { Escalation, ProjectOutput } from '../shared/types';

interface Props {
  projectId?: string;
  projectName?: string;
  liveMode: boolean;
  openSignoff?: Escalation;
  onResolveEscalation?: (esc: Escalation, choice: string) => void;
}

function stageBadge(name: string): { label: string; color: string; bg: string } | null {
  const low = name.toLowerCase();
  if (low.includes('-polished.') || low.includes('design-polished.') || low.includes('-polish.md')) {
    return { label: 'Polished', color: 'var(--signal-ok)', bg: 'rgba(34,197,94,0.14)' };
  }
  if (low.includes('-prototype.html') || low === 'design.figcraft') {
    return { label: 'Pre-polish', color: 'var(--signal-warn)', bg: 'rgba(245,158,11,0.14)' };
  }
  if (low.includes('-critique.md')) {
    return { label: 'Critique', color: 'var(--accent)', bg: 'var(--accent-soft)' };
  }
  return null;
}

const IMAGE_EXTS = new Set(['png', 'jpg', 'jpeg', 'webp', 'svg']);
const TEXT_EXTS = new Set([
  'md', 'txt', 'go', 'ts', 'tsx', 'js', 'jsx', 'css', 'json', 'yaml', 'yml', 'sql', 'py', 'sh',
]);

function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / (1024 * 1024)).toFixed(2)} MB`;
}

function groupFolder(it: ProjectOutput): string {
  const low = it.rel_path.toLowerCase();
  const name = it.name.toLowerCase();
  if (low.includes('-variants/') || name.includes('-variants')) return 'Variants';
  if (name.includes('-brief') || low.includes('brief')) return 'Briefs';
  if (name.includes('prototype') || name.endsWith('.figcraft')) return 'Prototypes & FigCraft';
  if (name.includes('critique') || name.includes('-qa') || name.includes('polish') || name.includes('factcheck')) return 'Critique, QA & Polish';
  if (low.includes('vault/40-specs/') || name.includes('-spec') || name.includes('-outline') || name.includes('-synthesis')) return 'Specs & Outlines';
  if (low.includes('vault/20-research/') || name.includes('-report')) return 'Research & Reports';
  if (low.includes('vault/50-decisions/')) return 'Decisions';
  if (low.startsWith('docs/user/')) return 'User Docs';
  if (it.category === 'code') return 'Code';
  if (it.category === 'design') return 'Design Assets';
  return 'Other Docs';
}

export const OutputsView: React.FC<Props> = ({ projectId, projectName, liveMode, openSignoff, onResolveEscalation }) => {
  const [items, setItems] = useState<ProjectOutput[]>([]);
  const [filter, setFilter] = useState<'all' | 'design' | 'docs' | 'code'>('all');
  const [query, setQuery] = useState('');
  const [selected, setSelected] = useState<ProjectOutput | null>(null);
  const [textContent, setTextContent] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [rawMd, setRawMd] = useState(false);
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  const [compareMode, setCompareMode] = useState(false);
  const [reviewText, setReviewText] = useState('');

  const load = async () => {
    if (!liveMode || !projectId) {
      setItems([]);
      setSelected(null);
      return;
    }
    setLoading(true);
    try {
      const list = await loomApi.projectOutputs(projectId);
      setItems(list);
      setSelected((prev) => (prev && list.some((x) => x.rel_path === prev.rel_path) ? prev : list[0] ?? null));
    } catch {
      setItems([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void load();
  }, [liveMode, projectId]);

  useEffect(() => {
    if (!selected || !TEXT_EXTS.has(selected.ext.toLowerCase())) {
      setTextContent('');
      return;
    }
    fetch(selected.url)
      .then((r) => r.text())
      .then((t) => setTextContent(t))
      .catch(() => setTextContent('Failed to load preview.'));
  }, [selected]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setFullscreen(false);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const counts = useMemo(() => {
    const c = { all: items.length, design: 0, docs: 0, code: 0 };
    items.forEach((it) => {
      c[it.category]++;
    });
    return c;
  }, [items]);

  const filtered = useMemo(() => {
    return items.filter((it) => {
      if (filter !== 'all' && it.category !== filter) return false;
      if (query.trim() && !it.rel_path.toLowerCase().includes(query.toLowerCase())) return false;
      return true;
    });
  }, [items, filter, query]);

  const grouped = useMemo(() => {
    const map = new Map<string, ProjectOutput[]>();
    filtered.forEach((it) => {
      const g = groupFolder(it);
      map.set(g, [...(map.get(g) ?? []), it]);
    });
    return [...map.entries()].sort((a, b) => a[0].localeCompare(b[0]));
  }, [filtered]);

  const comparePair = useMemo(() => {
    const polished = items.find((x) => x.name.toLowerCase().endsWith('-polished.html'));
    const before = items.find((x) => x.name.toLowerCase().endsWith('-prototype.html'));
    return polished && before ? { before, polished } : null;
  }, [items]);

  const catIcon = (cat: ProjectOutput['category']) =>
    cat === 'design' ? Palette : cat === 'docs' ? FileText : Code2;

  const isImg = selected ? IMAGE_EXTS.has(selected.ext.toLowerCase()) : false;
  const isHtml = selected ? selected.ext.toLowerCase() === 'html' : false;
  const isText = selected ? TEXT_EXTS.has(selected.ext.toLowerCase()) : false;

  return (
    <div className="space-y-4">
      {openSignoff && onResolveEscalation && (
        <div
          className="rounded-2xl border p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
          style={{
            background: 'rgba(245,158,11,0.10)',
            borderColor: 'rgba(245,158,11,0.35)',
          }}
        >
          <div className="flex items-start gap-3">
            <Hand className="w-5 h-5 shrink-0 mt-0.5" style={{ color: 'var(--signal-warn)' }} />
            <div>
              <div className="text-sm font-semibold">Final Review Checkpoint</div>
              <p className="text-xs opacity-85 mt-0.5">
                Inspect the polished output and critique notes below. Approve to finish, or send revision notes back to the Designer.
              </p>
            </div>
          </div>
          <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-2 shrink-0 w-full lg:w-auto">
            <input
              value={reviewText}
              onChange={(e) => setReviewText(e.target.value)}
              placeholder="Write feedback if requesting changes…"
              className="rounded-xl px-3 py-2 text-xs surface-2 border focus:outline-none focus:ring-1 min-w-[240px]"
              style={{ borderColor: 'var(--border)' }}
            />
            <button
              onClick={() => {
                onResolveEscalation(openSignoff, `changes:${reviewText.trim() || 'Please refine layout, contrast, and polish.'}`);
                setReviewText('');
              }}
              className="px-3 py-2 rounded-xl text-xs font-medium surface-2 hover:opacity-85 whitespace-nowrap"
            >
              Request Changes
            </button>
            <button
              onClick={() => onResolveEscalation(openSignoff, 'approved-final')}
              className="px-3.5 py-2 rounded-xl text-xs font-semibold text-white whitespace-nowrap"
              style={{ background: 'var(--signal-ok)' }}
            >
              Approve & Complete
            </button>
          </div>
        </div>
      )}

      <div className="surface rounded-2xl p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 className="font-display text-lg font-semibold">Project Outputs</h2>
          <p className="text-xs mt-0.5" style={{ color: 'var(--text-muted)' }}>
            {projectName
              ? `All final design, documentation, and code deliverables in ${projectName}.`
              : 'Select or create a project to browse its generated outputs.'}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {comparePair && (
            <button
              onClick={() => setCompareMode((v) => !v)}
              className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl text-xs font-semibold transition"
              style={{
                background: compareMode ? 'var(--accent)' : 'var(--surface-2)',
                color: compareMode ? '#fff' : 'var(--text)',
              }}
            >
              <Columns2 className="w-3.5 h-3.5" />
              {compareMode ? 'Exit Compare' : 'Compare Before / After'}
            </button>
          )}
          <div className="flex items-center gap-1 p-1 rounded-xl surface-2">
            {(['all', 'design', 'docs', 'code'] as const).map((k) => (
              <button
                key={k}
                onClick={() => setFilter(k)}
                className="px-2.5 py-1.5 rounded-lg text-xs font-medium capitalize transition"
                style={{
                  background: filter === k ? 'var(--accent)' : 'transparent',
                  color: filter === k ? '#fff' : 'var(--text-muted)',
                }}
              >
                {k} ({counts[k]})
              </button>
            ))}
          </div>
          <button
            onClick={() => void load()}
            className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl text-xs font-medium surface-2 hover:opacity-85"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
            Refresh
          </button>
        </div>
      </div>

      {items.length === 0 ? (
        <div className="surface rounded-2xl p-10 text-center text-sm" style={{ color: 'var(--text-muted)' }}>
          {liveMode
            ? 'No final deliverables generated yet for this project.'
            : 'Connect to the live Loom daemon to browse project outputs.'}
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          <div className="surface rounded-2xl p-3 flex flex-col gap-2 max-h-[70vh]">
            <div className="flex items-center gap-2 px-2.5 py-1.5 rounded-xl surface-2">
              <Search className="w-3.5 h-3.5" style={{ color: 'var(--text-muted)' }} />
              <input
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Filter files…"
                className="w-full bg-transparent text-xs focus:outline-none"
              />
            </div>
            <div className="overflow-y-auto space-y-1.5 flex-1 pr-1">
              {grouped.map(([folderName, list]) => {
                const isClosed = Boolean(collapsed[folderName]) && !query.trim();
                return (
                  <div key={folderName} className="space-y-0.5">
                    <button
                      type="button"
                      onClick={() =>
                        setCollapsed((prev) => ({ ...prev, [folderName]: !prev[folderName] }))
                      }
                      className="w-full flex items-center justify-between px-2 py-1.5 rounded-lg text-[11px] font-semibold hover:bg-white/5 transition"
                      style={{ color: 'var(--text-muted)' }}
                    >
                      <span className="inline-flex items-center gap-1.5 truncate">
                        {isClosed ? (
                          <ChevronRight className="w-3.5 h-3.5 shrink-0" />
                        ) : (
                          <ChevronDown className="w-3.5 h-3.5 shrink-0" />
                        )}
                        <Folder className="w-3.5 h-3.5 shrink-0" style={{ color: 'var(--accent)' }} />
                        <span className="truncate">{folderName}</span>
                      </span>
                      <span className="font-mono text-[10px] tabular-nums">{list.length}</span>
                    </button>
                    {!isClosed && (
                      <div className="pl-3 space-y-0.5">
                        {list.map((it) => {
                          const Icon = catIcon(it.category);
                          const active = selected?.rel_path === it.rel_path;
                          return (
                            <button
                              key={it.rel_path}
                              onClick={() => setSelected(it)}
                              className="w-full text-left px-2.5 py-2 rounded-xl flex items-start gap-2 transition"
                              style={{
                                background: active ? 'var(--accent-soft)' : 'transparent',
                                border: `1px solid ${active ? 'var(--accent)' : 'transparent'}`,
                              }}
                            >
                              <Icon className="w-3.5 h-3.5 shrink-0 mt-0.5" style={{ color: active ? 'var(--accent)' : 'var(--text-muted)' }} />
                              <div className="min-w-0 flex-1">
                                <div className="flex items-center gap-1.5">
                                  <span className="text-xs font-medium truncate">{it.name}</span>
                                  {(() => {
                                    const badge = stageBadge(it.name);
                                    return badge ? (
                                      <span
                                        className="text-[9px] font-mono px-1.5 py-0.5 rounded-full shrink-0"
                                        style={{ background: badge.bg, color: badge.color }}
                                      >
                                        {badge.label}
                                      </span>
                                    ) : null;
                                  })()}
                                </div>
                                <div className="text-[10px] font-mono truncate" style={{ color: 'var(--text-muted)' }}>
                                  {formatBytes(it.size_bytes)} · {it.ext.toUpperCase() || 'FILE'}
                                </div>
                              </div>
                            </button>
                          );
                        })}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          </div>

          <div className="lg:col-span-2 surface rounded-2xl overflow-hidden flex flex-col min-h-[60vh]">
            {compareMode && comparePair ? (
              <div className="flex-1 grid grid-cols-1 md:grid-cols-2 gap-3 p-4">
                <div className="flex flex-col rounded-xl border overflow-hidden" style={{ borderColor: 'var(--border)' }}>
                  <div className="px-3 py-2 text-xs font-semibold flex items-center justify-between surface-2">
                    <span>Before (Pre-polish)</span>
                    <span className="font-mono text-[10px]" style={{ color: 'var(--signal-warn)' }}>{comparePair.before.name}</span>
                  </div>
                  <iframe
                    title="Before prototype"
                    sandbox="allow-scripts allow-same-origin"
                    src={comparePair.before.url}
                    className="w-full flex-1 min-h-[58vh] border-0 bg-white"
                  />
                </div>
                <div className="flex flex-col rounded-xl border overflow-hidden" style={{ borderColor: 'var(--border)' }}>
                  <div className="px-3 py-2 text-xs font-semibold flex items-center justify-between surface-2">
                    <span>After (Polished)</span>
                    <span className="font-mono text-[10px]" style={{ color: 'var(--signal-ok)' }}>{comparePair.polished.name}</span>
                  </div>
                  <iframe
                    title="After polished"
                    sandbox="allow-scripts allow-same-origin"
                    src={comparePair.polished.url}
                    className="w-full flex-1 min-h-[58vh] border-0 bg-white"
                  />
                </div>
              </div>
            ) : selected ? (
              <>
                <div className="px-4 py-3 border-b flex items-center justify-between gap-2" style={{ borderColor: 'var(--border)' }}>
                  <div className="min-w-0">
                    <div className="font-display text-sm font-semibold truncate">{selected.name}</div>
                    <div className="text-[11px] font-mono truncate" style={{ color: 'var(--text-muted)' }}>
                      {selected.category} · {selected.rel_path} · {formatBytes(selected.size_bytes)}
                    </div>
                  </div>
                  <div className="flex items-center gap-1.5 shrink-0">
                    {selected.ext.toLowerCase() === 'md' && (
                      <div className="flex items-center gap-0.5 p-0.5 rounded-lg surface-2 text-[10px]">
                        <button
                          onClick={() => setRawMd(false)}
                          className="px-2 py-0.5 rounded-md font-medium"
                          style={{ background: !rawMd ? 'var(--accent)' : 'transparent', color: !rawMd ? '#fff' : 'var(--text-muted)' }}
                        >
                          Preview
                        </button>
                        <button
                          onClick={() => setRawMd(true)}
                          className="px-2 py-0.5 rounded-md font-medium"
                          style={{ background: rawMd ? 'var(--accent)' : 'transparent', color: rawMd ? '#fff' : 'var(--text-muted)' }}
                        >
                          Raw
                        </button>
                      </div>
                    )}
                    {(isImg || isHtml) && (
                      <button
                        aria-label="Fullscreen preview"
                        onClick={() => setFullscreen(true)}
                        className="p-1.5 rounded-lg surface-2 hover:opacity-80"
                      >
                        <Maximize2 className="w-4 h-4" />
                      </button>
                    )}
                    <a
                      href={`${selected.url}&download=1`}
                      className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-medium surface-2 hover:opacity-85"
                    >
                      <Download className="w-3.5 h-3.5" />
                      Download
                    </a>
                  </div>
                </div>
                <div className="flex-1 overflow-auto p-4">
                  {isImg ? (
                    <img
                      src={selected.url}
                      alt={selected.name}
                      onClick={() => setFullscreen(true)}
                      className="max-h-[60vh] mx-auto rounded-xl object-contain cursor-zoom-in"
                    />
                  ) : isHtml ? (
                    <iframe
                      title={selected.name}
                      sandbox="allow-scripts allow-same-origin"
                      src={selected.url}
                      className="w-full h-[60vh] rounded-xl border-0 bg-white"
                    />
                  ) : isText ? (
                    selected.ext.toLowerCase() === 'md' && !rawMd ? (
                      <div className="max-w-3xl">
                        <MarkdownView content={textContent} />
                      </div>
                    ) : (
                      <pre className="text-xs font-mono whitespace-pre-wrap leading-relaxed">
                        {textContent}
                      </pre>
                    )
                  ) : (
                    <div className="h-full flex flex-col items-center justify-center text-center gap-3 py-16">
                      <div className="text-sm font-medium">{selected.name}</div>
                      <p className="text-xs" style={{ color: 'var(--text-muted)' }}>
                        Binary file ({selected.ext.toUpperCase() || 'file'}) — download to open in its native app.
                      </p>
                      <a
                        href={`${selected.url}&download=1`}
                        className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-xs font-semibold text-white"
                        style={{ background: 'var(--accent)' }}
                      >
                        <Download className="w-3.5 h-3.5" />
                        Download {selected.name}
                      </a>
                    </div>
                  )}
                </div>
              </>
            ) : (
              <div className="flex-1 flex items-center justify-center text-sm" style={{ color: 'var(--text-muted)' }}>
                Select a file to preview.
              </div>
            )}
          </div>
        </div>
      )}

      {fullscreen && selected && (isImg || isHtml) && (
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
            <span className="font-display text-sm font-semibold truncate">{selected.rel_path}</span>
            <button
              aria-label="Close fullscreen"
              onClick={() => setFullscreen(false)}
              className="p-1.5 rounded-lg surface-2 hover:opacity-80"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
          <div className="flex-1 p-6 overflow-auto flex items-center justify-center" onClick={(e) => e.stopPropagation()}>
            {isImg ? (
              <img src={selected.url} alt={selected.name} className="max-w-full max-h-full rounded-xl object-contain" />
            ) : (
              <iframe
                title={selected.name}
                sandbox="allow-scripts allow-same-origin"
                src={selected.url}
                className="w-full h-full min-h-[75vh] rounded-xl border-0 bg-white"
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
};
