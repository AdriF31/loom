import React, { useEffect, useMemo, useState } from 'react';
import {
  CheckCircle2,
  Circle,
  GitBranch,
  Hand,
  Loader2,
  ShieldCheck,
  Wrench,
  X,
  XCircle,
  Zap,
} from 'lucide-react';
import { loomApi } from '../shared/api';
import { MarkdownView } from '../shared/MarkdownView';
import type { Escalation, LoomEvent, MissionDetail, NoteIndex, Task } from '../shared/types';

interface Props {
  detail: MissionDetail;
  events: LoomEvent[];
  notes: NoteIndex[];
  onResolveEscalation: (esc: Escalation, choice: string) => void;
  onRetryTask: (taskId: string) => void;
  onOpenVariants: () => void;
  onOpenOutputs: () => void;
  onTick: () => void;
  liveMode: boolean;
}

function fmtTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleTimeString([], { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

const statusMeta: Record<Task['status'], { label: string; color: string; bg: string }> = {
  done: { label: 'Done', color: 'var(--signal-ok)', bg: 'rgba(34,197,94,0.14)' },
  skipped: { label: 'Skipped', color: 'var(--text-muted)', bg: 'rgba(148,163,184,0.14)' },
  running: { label: 'Running', color: 'var(--signal-run)', bg: 'rgba(56,189,248,0.15)' },
  waiting_human: { label: 'Needs you', color: 'var(--signal-warn)', bg: 'rgba(245,158,11,0.16)' },
  failed: { label: 'Failed', color: 'var(--signal-err)', bg: 'rgba(244,63,94,0.16)' },
  ready: { label: 'Ready', color: 'var(--accent)', bg: 'var(--accent-soft)' },
  pending: { label: 'Pending', color: 'var(--text-muted)', bg: 'rgba(148,163,184,0.10)' },
};

function computeColumns(tasks: Task[], fromTo: Map<string, string[]>, toFrom: Map<string, string[]>) {
  const level = new Map<string, number>();
  const visit = (id: string, stack = new Set<string>()): number => {
    if (level.has(id)) return level.get(id)!;
    if (stack.has(id)) return 0;
    stack.add(id);
    const deps = toFrom.get(id) ?? [];
    const maxDep = deps.length === 0 ? -1 : Math.max(...deps.map((d) => visit(d, stack)));
    const lv = maxDep + 1;
    level.set(id, lv);
    return lv;
  };
  tasks.forEach((t) => visit(t.node_id));
  const cols: Task[][] = [];
  tasks.forEach((t) => {
    const lv = level.get(t.node_id) ?? 0;
    if (!cols[lv]) cols[lv] = [];
    cols[lv].push(t);
  });
  return cols.filter(Boolean);
}

export const MissionCanvas: React.FC<Props> = ({ detail, events, notes, onResolveEscalation, onRetryTask, onOpenVariants, onOpenOutputs, onTick, liveMode }) => {
  const [selected, setSelected] = useState<Task | null>(null);
  const [reviewText, setReviewText] = useState('');
  const [history, setHistory] = useState<LoomEvent[]>([]);
  const [decisionPreview, setDecisionPreview] = useState<string>('');
  const tasks = detail.tasks ?? [];
  const edges = detail.edges ?? [];
  const runs = detail.runs ?? [];
  const escalations = detail.escalations ?? [];
  const openEscs = escalations.filter((e) => e.status === 'open');

  useEffect(() => {
    if (!liveMode || !detail.mission.id) {
      setHistory([]);
      return;
    }
    loomApi
      .missionEvents(detail.mission.id)
      .then((list) => setHistory(list))
      .catch(() => setHistory([]));
  }, [liveMode, detail.mission.id]);

  const nodeEvents = useMemo(() => {
    if (!selected) return [];
    const byId = new Map<number, LoomEvent>();
    history.forEach((e) => byId.set(e.id, e));
    events.forEach((e) => {
      if (!e.mission_id || e.mission_id === detail.mission.id) byId.set(e.id, e);
    });
    return [...byId.values()]
      .filter((e) => e.task_id === selected.id || String(e.payload?.node ?? '') === selected.node_id)
      .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime());
  }, [selected, history, events, detail.mission.id]);

  const nodeTools = nodeEvents.filter((e) => e.kind === 'tool_call');

  const relatedDecision = useMemo(() => {
    if (!selected) return null;
    return (
      notes.find(
        (n) =>
          (n.type === 'decision' || n.path.toLowerCase().includes('50-decisions/')) &&
          (!n.mission_id || n.mission_id === detail.mission.id),
      ) ?? null
    );
  }, [selected, notes, detail.mission.id]);

  useEffect(() => {
    if (!liveMode || !relatedDecision?.path) {
      setDecisionPreview('');
      return;
    }
    loomApi
      .vaultNoteContent(relatedDecision.path)
      .then((r) => setDecisionPreview(r.content))
      .catch(() => setDecisionPreview(''));
  }, [liveMode, relatedDecision?.path]);

  const columns = useMemo(() => {
    const fromTo = new Map<string, string[]>();
    const toFrom = new Map<string, string[]>();
    edges.forEach((e) => {
      fromTo.set(e.from_node, [...(fromTo.get(e.from_node) ?? []), e.to_node]);
      toFrom.set(e.to_node, [...(toFrom.get(e.to_node) ?? []), e.from_node]);
    });
    return computeColumns(tasks, fromTo, toFrom);
  }, [tasks, edges]);

  const matchingRuns = selected
    ? runs.filter((r) => r.task_id === selected.id)
    : [];

  return (
    <div className="space-y-4">
      {openEscs.length > 0 && (
        <div
          className="rounded-xl border p-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3"
          style={{
            background: 'rgba(245,158,11,0.10)',
            borderColor: 'rgba(245,158,11,0.35)',
          }}
        >
          <div className="flex items-start gap-3">
            <Hand className="w-5 h-5 shrink-0 mt-0.5" style={{ color: 'var(--signal-warn)' }} />
            <div>
              <div className="text-sm font-semibold">
                Human checkpoint: {openEscs[0].code}
              </div>
              <p className="text-sm opacity-85 mt-0.5">{openEscs[0].prompt}</p>
            </div>
          </div>
          <div className="flex flex-col sm:flex-row sm:items-center gap-2 shrink-0">
            {openEscs[0].task_id.endsWith(':human_signoff') ? (
              <div className="flex flex-col gap-2 w-full sm:w-80">
                <textarea
                  rows={2}
                  value={reviewText}
                  onChange={(e) => setReviewText(e.target.value)}
                  placeholder="Write review notes or changes to request…"
                  className="w-full rounded-lg px-2.5 py-1.5 text-xs surface-2 border focus:outline-none focus:ring-1"
                  style={{ borderColor: 'var(--border)' }}
                />
                <div className="flex flex-wrap items-center gap-2">
                  <button
                    onClick={onOpenOutputs}
                    className="px-3 py-1.5 rounded-lg text-xs font-semibold text-white transition-transform active:scale-95"
                    style={{ background: 'var(--accent)' }}
                  >
                    Open Outputs to Review →
                  </button>
                  <button
                    onClick={() => {
                      onResolveEscalation(openEscs[0], `changes:${reviewText.trim() || 'Please tighten layout, contrast, and polish.'}`);
                      setReviewText('');
                    }}
                    className="px-2.5 py-1.5 rounded-lg text-xs font-medium surface-2 hover:opacity-85 transition"
                  >
                    Request Changes
                  </button>
                  <button
                    onClick={() => onResolveEscalation(openEscs[0], 'approved-final')}
                    className="px-2.5 py-1.5 rounded-lg text-xs font-semibold text-white transition"
                    style={{ background: 'var(--signal-ok)' }}
                  >
                    Approve & Complete
                  </button>
                </div>
              </div>
            ) : (
              <>
                <button
                  onClick={onOpenVariants}
                  className="px-3.5 py-2 rounded-lg text-sm font-semibold text-white transition-transform active:scale-95"
                  style={{ background: 'var(--accent)' }}
                >
                  Open Variants to Pick →
                </button>
                <button
                  onClick={() => onResolveEscalation(openEscs[0], 'approved-default')}
                  className="px-3 py-2 rounded-lg text-xs font-medium surface-2 hover:opacity-85 transition"
                >
                  Approve Default
                </button>
              </>
            )}
          </div>
        </div>
      )}

      <div className="surface rounded-2xl p-5">
        <div className="flex flex-wrap items-center justify-between gap-3 mb-5">
          <div>
            <div className="flex items-center gap-2">
              <span className="font-mono text-xs px-2 py-0.5 rounded surface-2">
                {detail.mission.pack_id}
              </span>
              <span className="text-xs" style={{ color: 'var(--text-muted)' }}>
                {tasks.length} nodes · {edges.length} edges
              </span>
            </div>
            <h2 className="font-display text-lg font-semibold mt-1">{detail.mission.title}</h2>
            <p className="text-sm mt-0.5 max-w-2xl" style={{ color: 'var(--text-muted)' }}>
              {detail.mission.goal}
            </p>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={onTick}
              className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-sm font-medium surface-2 hover:opacity-90 transition active:scale-95"
            >
              <Zap className="w-4 h-4" style={{ color: 'var(--accent)' }} />
              {liveMode ? 'Run Next Tick' : 'Step Preview'}
            </button>
          </div>
        </div>

        <div className="overflow-x-auto pb-2">
          <div className="flex items-stretch gap-5 min-w-max">
            {columns.map((col, colIdx) => (
              <div key={colIdx} className="flex flex-col justify-center gap-3 w-52 shrink-0">
                <div className="text-[11px] font-mono uppercase tracking-wider" style={{ color: 'var(--text-muted)' }}>
                  Stage {colIdx + 1}
                </div>
                {col.map((t) => {
                  const meta = statusMeta[t.status];
                  const isSel = selected?.id === t.id;
                  const isGate = t.kind === 'gate';
                  const isCheck = t.kind === 'checkpoint';
                  return (
                    <button
                      key={t.id}
                      onClick={() => setSelected(t)}
                      className="text-left rounded-xl p-3.5 transition-all focus-visible:outline-none focus-visible:ring-2"
                      style={{
                        background: isGate ? 'var(--surface-2)' : 'var(--surface)',
                        border: isSel
                          ? '1px solid var(--accent)'
                          : `1px solid ${t.status === 'waiting_human' ? 'rgba(245,158,11,0.45)' : 'var(--border)'}`,
                        boxShadow: isSel ? '0 0 0 3px var(--accent-soft)' : undefined,
                      }}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="inline-flex items-center gap-1.5 text-xs font-mono">
                          {isGate ? (
                            <ShieldCheck className="w-3.5 h-3.5" style={{ color: 'var(--signal-ok)' }} />
                          ) : isCheck ? (
                            <Hand className="w-3.5 h-3.5" style={{ color: 'var(--signal-warn)' }} />
                          ) : t.status === 'done' ? (
                            <CheckCircle2 className="w-3.5 h-3.5" style={{ color: meta.color }} />
                          ) : t.status === 'running' ? (
                            <Loader2 className="w-3.5 h-3.5 animate-spin" style={{ color: meta.color }} />
                          ) : t.status === 'failed' ? (
                            <XCircle className="w-3.5 h-3.5" style={{ color: meta.color }} />
                          ) : (
                            <Circle className="w-3.5 h-3.5" style={{ color: meta.color }} />
                          )}
                          <span>{isGate ? '0-token gate' : t.role}</span>
                        </span>
                        <span
                          className="text-[11px] font-medium px-2 py-0.5 rounded-full"
                          style={{ color: meta.color, background: meta.bg }}
                        >
                          {meta.label}
                        </span>
                      </div>
                      <div className="font-display text-sm font-semibold mt-2 truncate">
                        {t.node_id}
                      </div>
                      <div className="flex items-center justify-between mt-2 text-[11px] font-mono" style={{ color: 'var(--text-muted)' }}>
                        <span>tier: {t.tier || '—'}</span>
                        {t.worktree_path && (
                          <span className="inline-flex items-center gap-1">
                            <GitBranch className="w-3 h-3" /> wt
                          </span>
                        )}
                      </div>
                    </button>
                  );
                })}
              </div>
            ))}
          </div>
        </div>
      </div>

      {selected && (
        <div className="surface rounded-2xl p-5">
          <div className="flex items-start justify-between gap-3">
            <div>
              <div className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>
                Node Inspector · {selected.kind}
              </div>
              <h3 className="font-display text-base font-semibold mt-0.5">{selected.node_id}</h3>
            </div>
            <button
              aria-label="Close inspector"
              onClick={() => setSelected(null)}
              className="p-1.5 rounded-lg surface-2 hover:opacity-80"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 mt-4 text-sm">
            <div className="surface-2 rounded-xl p-3">
              <div className="text-xs" style={{ color: 'var(--text-muted)' }}>Role</div>
              <div className="font-mono font-medium mt-1">{selected.role || 'deterministic'}</div>
            </div>
            <div className="surface-2 rounded-xl p-3">
              <div className="text-xs" style={{ color: 'var(--text-muted)' }}>Status / Attempts</div>
              <div className="font-mono font-medium mt-1 tabular-nums">
                {selected.status} · {selected.attempt_count}
              </div>
            </div>
            <div className="surface-2 rounded-xl p-3">
              <div className="text-xs" style={{ color: 'var(--text-muted)' }}>Worktree</div>
              <div className="font-mono text-xs truncate mt-1">
                {selected.worktree_path || 'main workspace'}
              </div>
            </div>
          </div>
          {selected.last_error && (
            <div
              className="mt-3 rounded-xl p-3 text-xs font-mono flex flex-col sm:flex-row sm:items-center justify-between gap-2"
              style={{ background: 'rgba(244,63,94,0.12)', color: 'var(--signal-err)' }}
            >
              <span className="break-all">{selected.last_error}</span>
              {selected.status === 'failed' && (
                <button
                  onClick={() => onRetryTask(selected.id)}
                  className="shrink-0 px-3 py-1.5 rounded-lg text-xs font-semibold text-white transition active:scale-95"
                  style={{ background: 'var(--signal-err)' }}
                >
                  Retry with Error Context
                </button>
              )}
            </div>
          )}
          {matchingRuns.length > 0 && (
            <div className="mt-4 space-y-2">
              <div className="text-xs font-medium" style={{ color: 'var(--text-muted)' }}>
                Recorded CLI Runs
              </div>
              {matchingRuns.map((r) => (
                <div key={r.id} className="surface-2 rounded-xl p-3 text-xs space-y-1.5">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="font-mono">
                      {r.id} · {r.runner_kind} ({r.model_tier}) · {r.resumed ? 'resumed' : 'cold'} · {(r.packet_bytes / 1024).toFixed(1)} KB · <span style={{ color: 'var(--accent)' }}>~{r.est_tokens_in + r.est_tokens_out} tok</span> ({r.est_tokens_in} in / {r.est_tokens_out} out)
                    </div>
                    <div className="flex flex-wrap gap-1">
                      {(r.skills_used ?? []).map((s) => (
                        <span key={s} className="px-1.5 py-0.5 rounded bg-black/20 font-mono text-[10px]">
                          {s}
                        </span>
                      ))}
                    </div>
                  </div>
                  {r.summary && (
                    <div className="text-[11px] font-mono opacity-80 whitespace-pre-wrap line-clamp-3">
                      {r.summary}
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}

          <div className="mt-4 grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="space-y-2">
              <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text-muted)' }}>
                <Wrench className="w-3.5 h-3.5" style={{ color: 'var(--signal-run)' }} />
                Tool Calls by Timestamp ({nodeTools.length})
              </div>
              {nodeTools.length === 0 ? (
                <div className="surface-2 rounded-xl p-3 text-[11px] font-mono" style={{ color: 'var(--text-muted)' }}>
                  No tool calls logged for this node yet.
                </div>
              ) : (
                <div className="surface-2 rounded-xl p-2 max-h-56 overflow-y-auto space-y-1 font-mono text-[11px]">
                  {nodeTools.map((ev) => (
                    <div key={ev.id} className="flex items-start justify-between gap-2 px-2 py-1.5 rounded-lg bg-black/15">
                      <div className="min-w-0">
                        <span className="font-semibold" style={{ color: 'var(--signal-run)' }}>
                          {String(ev.payload?.tool ?? 'cli_tool')}
                        </span>
                        <div className="opacity-80 truncate">{String(ev.payload?.detail ?? '')}</div>
                      </div>
                      <span className="shrink-0 tabular-nums" style={{ color: 'var(--text-muted)' }}>
                        {fmtTime(ev.created_at)}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="space-y-2">
              <div className="text-xs font-medium" style={{ color: 'var(--text-muted)' }}>
                Decision & Timeline ({nodeEvents.length})
              </div>
              {relatedDecision && decisionPreview ? (
                <div className="surface-2 rounded-xl p-3 max-h-56 overflow-y-auto">
                  <div className="font-mono text-[10px] mb-1.5" style={{ color: 'var(--accent)' }}>
                    {relatedDecision.note_id}
                  </div>
                  <MarkdownView content={decisionPreview} />
                </div>
              ) : nodeEvents.length > 0 ? (
                <div className="surface-2 rounded-xl p-2 max-h-56 overflow-y-auto space-y-1 font-mono text-[11px]">
                  {nodeEvents.map((ev) => (
                    <div key={ev.id} className="flex items-center justify-between gap-2 px-2 py-1">
                      <span style={{ color: ev.kind === 'rule_transition' ? 'var(--signal-ok)' : ev.kind === 'gate_failed' ? 'var(--signal-err)' : 'var(--accent)' }}>
                        {ev.kind}
                      </span>
                      <span className="tabular-nums" style={{ color: 'var(--text-muted)' }}>
                        {fmtTime(ev.created_at)}
                      </span>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="surface-2 rounded-xl p-3 text-[11px] font-mono" style={{ color: 'var(--text-muted)' }}>
                  No decisions or events recorded yet.
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
