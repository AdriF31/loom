import React, { useEffect, useMemo, useState } from 'react';
import {
  ArrowRight,
  Bot,
  CheckCircle2,
  Code2,
  Compass,
  FileText,
  Hand,
  Loader2,
  Palette,
  Pause,
  Play,
  RotateCcw,
  Search,
  ShieldCheck,
  Sparkles,
  XCircle,
} from 'lucide-react';
import { loomApi } from '../shared/api';
import type { MissionDetail, Task } from '../shared/types';

interface Props {
  detail: MissionDetail;
  liveMode?: boolean;
}

interface AgentQ {
  id: string;
  from_role: string;
  to_role: string;
  question: string;
  answer?: string;
  status: string;
  created_at: string;
}

interface RoleVisual {
  label: string;
  accent: string;
  grad: string;
  icon: React.ComponentType<{ className?: string }>;
}

const ROLE_VISUALS: Record<string, RoleVisual> = {
  architect: { label: 'Architect', accent: '#8b5cf6', grad: 'linear-gradient(135deg,#7c3aed,#2563eb)', icon: Compass },
  strategist: { label: 'Strategist', accent: '#8b5cf6', grad: 'linear-gradient(135deg,#8b5cf6,#ec4899)', icon: Compass },
  designer: { label: 'Designer', accent: '#ec4899', grad: 'linear-gradient(135deg,#ec4899,#f97316)', icon: Palette },
  backend: { label: 'Backend', accent: '#0ea5e9', grad: 'linear-gradient(135deg,#0ea5e9,#10b981)', icon: Code2 },
  frontend: { label: 'Frontend', accent: '#f59e0b', grad: 'linear-gradient(135deg,#f59e0b,#ef4444)', icon: Sparkles },
  verifier: { label: 'Verifier', accent: '#10b981', grad: 'linear-gradient(135deg,#10b981,#06b6d4)', icon: ShieldCheck },
  critic: { label: 'Critic', accent: '#14b8a6', grad: 'linear-gradient(135deg,#14b8a6,#6366f1)', icon: ShieldCheck },
  'tech-writer': { label: 'Tech Writer', accent: '#a78bfa', grad: 'linear-gradient(135deg,#a78bfa,#38bdf8)', icon: FileText },
  editor: { label: 'Editor', accent: '#8b5cf6', grad: 'linear-gradient(135deg,#8b5cf6,#38bdf8)', icon: FileText },
  researcher: { label: 'Researcher', accent: '#06b6d4', grad: 'linear-gradient(135deg,#06b6d4,#6366f1)', icon: Search },
  scout: { label: 'Scout', accent: '#f43f5e', grad: 'linear-gradient(135deg,#f43f5e,#f59e0b)', icon: Search },
  'analyst-lead': { label: 'Analyst', accent: '#6366f1', grad: 'linear-gradient(135deg,#6366f1,#ec4899)', icon: Compass },
  writer: { label: 'Writer', accent: '#f97316', grad: 'linear-gradient(135deg,#f97316,#facc15)', icon: FileText },
  checker: { label: 'Checker', accent: '#22c55e', grad: 'linear-gradient(135deg,#22c55e,#14b8a6)', icon: ShieldCheck },
};

function getVisual(t: Task): RoleVisual {
  if (t.kind === 'gate') {
    return { label: '0-Token Gate', accent: '#22c55e', grad: 'linear-gradient(135deg,#16a34a,#06b6d4)', icon: ShieldCheck };
  }
  if (t.kind === 'checkpoint') {
    return { label: 'You', accent: '#f59e0b', grad: 'linear-gradient(135deg,#f59e0b,#f43f5e)', icon: Hand };
  }
  return ROLE_VISUALS[t.role] ?? { label: t.role || 'Agent', accent: '#7c5cfc', grad: 'linear-gradient(135deg,#7c5cfc,#38bdf8)', icon: Bot };
}

function statusRing(s: Task['status']): string {
  switch (s) {
    case 'done': return '#22c55e';
    case 'running': return '#38bdf8';
    case 'waiting_human': return '#f59e0b';
    case 'failed': return '#f43f5e';
    default: return 'rgba(148,163,184,0.35)';
  }
}

export const AgentFlow: React.FC<Props> = ({ detail, liveMode }) => {
  const tasks = detail.tasks ?? [];
  const edges = detail.edges ?? [];
  const runs = detail.runs ?? [];

  const [mode, setMode] = useState<'map' | 'timeline'>('map');
  const [focusNode, setFocusNode] = useState<string | null>(null);
  const [playing, setPlaying] = useState(false);
  const [stepIdx, setStepIdx] = useState<number>(-1);
  const [questions, setQuestions] = useState<AgentQ[]>([]);

  useEffect(() => {
    if (!liveMode || !detail.mission.id) {
      setQuestions([]);
      return;
    }
    loomApi
      .missionQuestions(detail.mission.id)
      .then((list) => setQuestions(list))
      .catch(() => setQuestions([]));
  }, [liveMode, detail.mission.id, runs.length]);

  const orderedNodes = useMemo(() => {
    const incoming = new Map<string, string[]>();
    edges.forEach((e) => incoming.set(e.to_node, [...(incoming.get(e.to_node) ?? []), e.from_node]));
    const depth = new Map<string, number>();
    const calc = (id: string, seen = new Set<string>()): number => {
      if (depth.has(id)) return depth.get(id)!;
      if (seen.has(id)) return 0;
      seen.add(id);
      const deps = incoming.get(id) ?? [];
      const d = deps.length === 0 ? 0 : Math.max(...deps.map((x) => calc(x, seen))) + 1;
      depth.set(id, d);
      return d;
    };
    tasks.forEach((t) => calc(t.node_id));
    return [...tasks].sort((a, b) => (depth.get(a.node_id) ?? 0) - (depth.get(b.node_id) ?? 0));
  }, [tasks, edges]);

  useEffect(() => {
    if (!playing || orderedNodes.length === 0) return;
    const id = window.setInterval(() => {
      setStepIdx((prev) => {
        if (prev + 1 >= orderedNodes.length) {
          setPlaying(false);
          return prev;
        }
        return prev + 1;
      });
    }, 1150);
    return () => window.clearInterval(id);
  }, [playing, orderedNodes.length]);

  const layout = useMemo(() => {
    const incoming = new Map<string, string[]>();
    edges.forEach((e) => incoming.set(e.to_node, [...(incoming.get(e.to_node) ?? []), e.from_node]));
    const level = new Map<string, number>();
    const calc = (id: string, seen = new Set<string>()): number => {
      if (level.has(id)) return level.get(id)!;
      if (seen.has(id)) return 0;
      seen.add(id);
      const deps = incoming.get(id) ?? [];
      const lv = deps.length === 0 ? 0 : Math.max(...deps.map((d) => calc(d, seen))) + 1;
      level.set(id, lv);
      return lv;
    };
    tasks.forEach((t) => calc(t.node_id));
    const cols = new Map<number, Task[]>();
    tasks.forEach((t) => {
      const lv = level.get(t.node_id) ?? 0;
      cols.set(lv, [...(cols.get(lv) ?? []), t]);
    });
    const maxCol = Math.max(0, ...cols.keys());
    const maxRow = Math.max(1, ...[...cols.values()].map((v) => v.length));
    const width = Math.max(760, (maxCol + 1) * 190 + 80);
    const height = Math.max(300, maxRow * 130 + 90);
    const pos = new Map<string, { x: number; y: number }>();
    cols.forEach((list, c) => {
      const x = 110 + c * ((width - 220) / Math.max(1, maxCol));
      list.forEach((t, i) => {
        const span = height - 120;
        const y = list.length === 1 ? height / 2 : 60 + (i / (list.length - 1)) * span;
        pos.set(t.node_id, { x, y });
      });
    });
    return { pos, width, height };
  }, [tasks, edges]);

  const activeNodeId = stepIdx >= 0 ? orderedNodes[stepIdx]?.node_id ?? null : focusNode;
  const connectedSet = useMemo(() => {
    const s = new Set<string>();
    if (!activeNodeId) return s;
    s.add(activeNodeId);
    edges.forEach((e) => {
      if (e.from_node === activeNodeId) s.add(e.to_node);
      if (e.to_node === activeNodeId) s.add(e.from_node);
    });
    return s;
  }, [activeNodeId, edges]);

  const taskByNode = useMemo(() => {
    const m = new Map<string, Task>();
    tasks.forEach((t) => m.set(t.node_id, t));
    return m;
  }, [tasks]);

  const activeTask = activeNodeId ? taskByNode.get(activeNodeId) ?? null : null;
  const activeRun = activeTask ? runs.find((r) => r.task_id === activeTask.id) ?? null : null;

  return (
    <div className="space-y-4">
      <div className="surface rounded-2xl p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <div className="inline-flex items-center gap-1.5 text-[11px] font-mono px-2 py-0.5 rounded-full" style={{ background: 'var(--accent-soft)', color: 'var(--accent)' }}>
            <Sparkles className="w-3 h-3" /> Agent Relay Map
          </div>
          <h2 className="font-display text-lg font-semibold mt-1.5">
            How Your Team Passes the Baton
          </h2>
          <p className="text-xs mt-0.5" style={{ color: 'var(--text-muted)' }}>
            Hover or click any agent to trace incoming & outgoing handoffs — or hit Replay to watch the flow step by step.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-1 p-1 rounded-xl surface-2">
            <button
              onClick={() => setMode('map')}
              className="px-2.5 py-1.5 rounded-lg text-xs font-medium transition"
              style={{
                background: mode === 'map' ? 'var(--accent)' : 'transparent',
                color: mode === 'map' ? '#fff' : 'var(--text-muted)',
              }}
            >
              Relay Map
            </button>
            <button
              onClick={() => setMode('timeline')}
              className="px-2.5 py-1.5 rounded-lg text-xs font-medium transition"
              style={{
                background: mode === 'timeline' ? 'var(--accent)' : 'transparent',
                color: mode === 'timeline' ? '#fff' : 'var(--text-muted)',
              }}
            >
              Handoff Feed
            </button>
          </div>
          <button
            onClick={() => {
              if (!playing && stepIdx + 1 >= orderedNodes.length) setStepIdx(0);
              else if (!playing && stepIdx < 0) setStepIdx(0);
              setPlaying((p) => !p);
            }}
            className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl text-xs font-semibold text-white transition active:scale-95"
            style={{ background: 'var(--accent)' }}
          >
            {playing ? <Pause className="w-3.5 h-3.5" /> : <Play className="w-3.5 h-3.5" />}
            {playing ? 'Pause' : 'Replay'}
          </button>
          {stepIdx >= 0 && (
            <button
              aria-label="Reset replay"
              onClick={() => { setPlaying(false); setStepIdx(-1); }}
              className="p-2 rounded-xl surface-2 hover:opacity-80"
            >
              <RotateCcw className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {mode === 'map' ? (
        <div className="surface rounded-2xl p-4 overflow-x-auto">
          <svg
            viewBox={`0 0 ${layout.width} ${layout.height}`}
            className="w-full min-w-[680px] h-auto"
          >
            <defs>
              <filter id="glow" x="-30%" y="-30%" width="160%" height="160%">
                <feGaussianBlur stdDeviation="4" result="blur" />
                <feMerge>
                  <feMergeNode in="blur" />
                  <feMergeNode in="SourceGraphic" />
                </feMerge>
              </filter>
            </defs>

            {edges.map((e) => {
              const a = layout.pos.get(e.from_node);
              const b = layout.pos.get(e.to_node);
              if (!a || !b) return null;
              const dx = (b.x - a.x) * 0.55;
              const d = `M ${a.x} ${a.y} C ${a.x + dx} ${a.y}, ${b.x - dx} ${b.y}, ${b.x} ${b.y}`;
              const fromT = taskByNode.get(e.from_node);
              const toT = taskByNode.get(e.to_node);
              const isFocus =
                !activeNodeId || e.from_node === activeNodeId || e.to_node === activeNodeId;
              const isLive =
                fromT?.status === 'done' && (toT?.status === 'running' || toT?.status === 'waiting_human');
              const stroke =
                isFocus && activeNodeId
                  ? 'var(--accent)'
                  : fromT?.status === 'done'
                    ? '#22c55e'
                    : 'rgba(148,163,184,0.32)';
              return (
                <g key={`${e.from_node}-${e.to_node}`} opacity={isFocus ? 1 : 0.2}>
                  <path
                    d={d}
                    fill="none"
                    stroke={stroke}
                    strokeWidth={isFocus && activeNodeId ? 3 : 2}
                    strokeLinecap="round"
                    className={isLive || (isFocus && activeNodeId) ? 'flow-edge-active' : undefined}
                    filter={isLive ? 'url(#glow)' : undefined}
                  />
                  {isLive && (
                    <circle r="4.5" fill="#38bdf8">
                      <animateMotion dur="1.4s" repeatCount="indefinite" path={d} />
                    </circle>
                  )}
                </g>
              );
            })}

            {questions.map((q) => {
              const fromT = tasks.find((t) => t.role === q.from_role);
              const toT = tasks.find((t) => t.role === q.to_role);
              if (!fromT || !toT) return null;
              const a = layout.pos.get(fromT.node_id);
              const b = layout.pos.get(toT.node_id);
              if (!a || !b) return null;
              const midX = (a.x + b.x) / 2;
              const midY = Math.min(a.y, b.y) - 55;
              const d = `M ${a.x} ${a.y} Q ${midX} ${midY} ${b.x} ${b.y}`;
              return (
                <g key={q.id}>
                  <path
                    d={d}
                    fill="none"
                    stroke="#f59e0b"
                    strokeWidth={2.2}
                    strokeDasharray="6 5"
                  />
                  <text
                    x={midX}
                    y={midY + 4}
                    textAnchor="middle"
                    fontSize="10"
                    fill="#f59e0b"
                    fontFamily="JetBrains Mono, monospace"
                  >
                    ask → ans
                  </text>
                </g>
              );
            })}

            {tasks.map((t) => {
              const p = layout.pos.get(t.node_id);
              if (!p) return null;
              const vis = getVisual(t);
              const Icon = vis.icon;
              const ring = statusRing(t.status);
              const isDim = Boolean(activeNodeId) && !connectedSet.has(t.node_id);
              const isActive = activeNodeId === t.node_id;
              return (
                <g
                  key={t.id}
                  transform={`translate(${p.x}, ${p.y})`}
                  opacity={isDim ? 0.28 : 1}
                  className="cursor-pointer transition-opacity"
                  onMouseEnter={() => { if (stepIdx < 0) setFocusNode(t.node_id); }}
                  onMouseLeave={() => { if (stepIdx < 0) setFocusNode(null); }}
                  onClick={() => { setPlaying(false); setStepIdx(-1); setFocusNode(focusNode === t.node_id ? null : t.node_id); }}
                >
                  <circle r={isActive ? 34 : 29} fill={ring} fillOpacity={isActive ? 0.22 : 0.1} stroke={ring} strokeWidth={isActive ? 3 : 2} />
                  <circle r="22" fill={vis.accent} fillOpacity={0.92} />
                  <foreignObject x="-11" y="-11" width="22" height="22">
                    <div className="w-full h-full flex items-center justify-center text-white">
                      <Icon className="w-4 h-4" />
                    </div>
                  </foreignObject>
                  <text y="47" textAnchor="middle" fontSize="11.5" fontWeight="700" fill="currentColor" fontFamily="Plus Jakarta Sans, Inter, sans-serif">
                    {t.node_id}
                  </text>
                  <text y="61" textAnchor="middle" fontSize="10" fill="var(--text-muted)" fontFamily="JetBrains Mono, monospace">
                    {vis.label}
                  </text>
                </g>
              );
            })}
          </svg>
        </div>
      ) : (
        <div className="space-y-2.5">
          {edges.map((e, i) => {
            const fromT = taskByNode.get(e.from_node);
            const toT = taskByNode.get(e.to_node);
            if (!fromT || !toT) return null;
            const fv = getVisual(fromT);
            const tv = getVisual(toT);
            const FIcon = fv.icon;
            const TIcon = tv.icon;
            const run = runs.find((r) => r.task_id === fromT.id);
            return (
              <div key={`${e.from_node}-${e.to_node}-${i}`} className="surface rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <div className="w-9 h-9 rounded-xl flex items-center justify-center text-white shrink-0" style={{ background: fv.grad }}>
                    <FIcon className="w-4 h-4" />
                  </div>
                  <div className="min-w-0">
                    <div className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>{fv.label}</div>
                    <div className="font-display text-sm font-semibold truncate">{fromT.node_id}</div>
                  </div>
                  <ArrowRight className="w-4 h-4 shrink-0" style={{ color: 'var(--accent)' }} />
                  <div className="w-9 h-9 rounded-xl flex items-center justify-center text-white shrink-0" style={{ background: tv.grad }}>
                    <TIcon className="w-4 h-4" />
                  </div>
                  <div className="min-w-0">
                    <div className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>{tv.label}</div>
                    <div className="font-display text-sm font-semibold truncate">{toT.node_id}</div>
                  </div>
                </div>
                <div className="flex items-center gap-2 text-[11px] font-mono">
                  {fromT.kind === 'gate' ? (
                    <span className="px-2 py-0.5 rounded-full" style={{ background: 'rgba(34,197,94,0.14)', color: 'var(--signal-ok)' }}>0-token</span>
                  ) : run ? (
                    <span className="px-2 py-0.5 rounded-full surface-2">
                      {run.runner_kind} · {(run.packet_bytes / 1024).toFixed(1)} KB
                    </span>
                  ) : (
                    <span className="px-2 py-0.5 rounded-full surface-2">{fromT.status}</span>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {activeTask && (
        <div className="surface rounded-2xl p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl flex items-center justify-center text-white shrink-0" style={{ background: getVisual(activeTask).grad }}>
              {activeTask.status === 'done' ? <CheckCircle2 className="w-5 h-5" /> : activeTask.status === 'running' ? <Loader2 className="w-5 h-5 animate-spin" /> : activeTask.status === 'failed' ? <XCircle className="w-5 h-5" /> : (() => { const I = getVisual(activeTask).icon; return <I className="w-5 h-5" />; })()}
            </div>
            <div>
              <div className="font-display text-sm font-semibold">
                {activeTask.node_id} · {getVisual(activeTask).label}
              </div>
              <div className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>
                {activeRun
                  ? `${activeRun.runner_kind} (${activeRun.model_tier}) · ${activeRun.resumed ? 'resumed' : 'cold'} · ${(activeRun.packet_bytes / 1024).toFixed(1)} KB`
                  : `status: ${activeTask.status}`}
              </div>
            </div>
          </div>
          {activeRun && (activeRun.skills_used ?? []).length > 0 && (
            <div className="flex flex-wrap gap-1">
              {(activeRun.skills_used ?? []).map((sk) => (
                <span key={sk} className="px-2 py-0.5 rounded-full text-[10px] font-mono surface-2">
                  {sk}
                </span>
              ))}
            </div>
          )}
        </div>
      )}
      {questions.length > 0 && (
        <div className="surface rounded-2xl p-4 space-y-2.5">
          <div className="font-display text-sm font-semibold" style={{ color: 'var(--signal-warn)' }}>
            Agent Q&A ({questions.length} · max 1 hop)
          </div>
          {questions.map((q) => (
            <div key={q.id} className="surface-2 rounded-xl p-3 text-xs space-y-1">
              <div className="font-mono font-semibold" style={{ color: 'var(--signal-warn)' }}>
                {q.from_role} → {q.to_role} · {q.status}
              </div>
              <div>{q.question}</div>
              {q.answer && (
                <div className="pt-1 border-t text-[11px]" style={{ borderColor: 'var(--border)', color: 'var(--text-muted)' }}>
                  <strong style={{ color: 'var(--text)' }}>Answer:</strong> {q.answer}
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
};
