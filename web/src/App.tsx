import React, { useCallback, useEffect, useState } from 'react';
import {
  Activity,
  AlertCircle,
  CheckCircle2,
  Command,
  FolderOpen,
  FolderPlus,
  GitFork,
  Layers,
  Loader2,
  Moon,
  Network,
  Pause,
  Play,
  Sparkles,
  Sun,
  Trash2,
} from 'lucide-react';
import { loomApi } from './shared/api';
import { DEMO_DETAIL, DEMO_NOTES, DEMO_PACKS } from './shared/demo';
import type {
  Escalation,
  LoomEvent,
  Mission,
  MissionDetail,
  NoteIndex,
  PackManifest,
  Project,
  ViewKey,
} from './shared/types';
import { MissionCanvas } from './features/MissionCanvas';
import { AgentFlow } from './features/AgentFlow';
import { VariantExplorer } from './features/VariantExplorer';
import { VaultGraph } from './features/VaultGraph';
import { OutputsView } from './features/OutputsView';
import { TelemetryView } from './features/TelemetryView';
import { CommandPalette } from './features/CommandPalette';
import { ProjectModal } from './features/ProjectModal';
import { ProjectDangerModal } from './features/ProjectDangerModal';

const NAV_ITEMS: { id: ViewKey; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
  { id: 'canvas', label: 'Canvas', icon: GitFork },
  { id: 'flow', label: 'Flow', icon: Sparkles },
  { id: 'variants', label: 'Variants', icon: Layers },
  { id: 'vault', label: 'Vault', icon: Network },
  { id: 'outputs', label: 'Outputs', icon: FolderOpen },
  { id: 'telemetry', label: 'Telemetry', icon: Activity },
];

export function App() {
  const [view, setView] = useState<ViewKey>('canvas');
  const [dark, setDark] = useState(true);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [projectModalOpen, setProjectModalOpen] = useState(false);
  const [dangerModalOpen, setDangerModalOpen] = useState(false);
  const [projectPreset, setProjectPreset] = useState<string | undefined>(undefined);
  const [liveMode, setLiveMode] = useState(false);
  const [paused, setPaused] = useState(false);
  const [activeRunner, setActiveRunner] = useState('kiro');
  const [runners, setRunners] = useState<{ kind: string; bin: string; available: boolean }[]>([
    { kind: 'agy', bin: 'agy', available: false },
    { kind: 'kiro', bin: 'kiro-cli', available: true },
    { kind: 'claude', bin: 'claude', available: true },
    { kind: 'fake', bin: 'built-in', available: true },
  ]);
  const [switchError, setSwitchError] = useState<string | null>(null);
  const [planningBacklog, setPlanningBacklog] = useState(false);
  const [backlogPhase, setBacklogPhase] = useState<'idle' | 'planning' | 'launching' | 'done' | 'error'>('idle');
  const [backlogElapsed, setBacklogElapsed] = useState(0);
  const [backlogMsg, setBacklogMsg] = useState<string | null>(null);

  useEffect(() => {
    if (!planningBacklog) return;
    setBacklogElapsed(0);
    const id = window.setInterval(() => setBacklogElapsed((s) => s + 1), 1000);
    return () => window.clearInterval(id);
  }, [planningBacklog]);

  const [packs, setPacks] = useState<PackManifest[]>(DEMO_PACKS);
  const [projects, setProjects] = useState<Project[]>([]);
  const [activeProjectId, setActiveProjectId] = useState<string>('');
  const [missions, setMissions] = useState<Mission[]>([DEMO_DETAIL.mission]);
  const [activeMissionId, setActiveMissionId] = useState<string>(DEMO_DETAIL.mission.id);
  const [detail, setDetail] = useState<MissionDetail | null>(DEMO_DETAIL);
  const [notes, setNotes] = useState<NoteIndex[]>(DEMO_NOTES);
  const [events, setEvents] = useState<LoomEvent[]>([]);

  useEffect(() => {
    document.documentElement.classList.toggle('dark', dark);
  }, [dark]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setPaletteOpen((v) => !v);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const refreshLive = useCallback(async (missionId?: string, projectId?: string) => {
    try {
      await loomApi.health();
      const [packMap, projs, sched, ns, rinfo] = await Promise.all([
        loomApi.packs(),
        loomApi.projects(),
        loomApi.schedulerStatus(),
        loomApi.vaultNotes(),
        loomApi.runners(),
      ]);
      setLiveMode(true);
      setPacks(Object.values(packMap));
      setProjects(projs);
      setPaused(sched.paused);
      setActiveRunner(rinfo.active);
      setRunners(rinfo.runners);
      setNotes(ns);
      const chosenProj =
        projectId && projs.some((p) => p.id === projectId)
          ? projectId
          : activeProjectId && projs.some((p) => p.id === activeProjectId)
            ? activeProjectId
            : projs[0]?.id ?? '';
      setActiveProjectId(chosenProj);
      const ms = await loomApi.missions(chosenProj || undefined);
      if (ms.length > 0) {
        const ordered = [...ms].sort((a, b) => {
          const na = a.title.match(/^BL-(\d+)/)?.[1];
          const nb = b.title.match(/^BL-(\d+)/)?.[1];
          if (na && nb) return Number(na) - Number(nb);
          return a.created_at.localeCompare(b.created_at);
        });
        setMissions(ordered);
        const pick =
          missionId && ordered.some((m) => m.id === missionId)
            ? missionId
            : (ordered.find((m) => m.status === 'active') ?? ordered[0]).id;
        setActiveMissionId(pick);
        const d = await loomApi.missionDetail(pick);
        setDetail(d);
      } else {
        setMissions([]);
        setActiveMissionId('');
        setDetail(null);
      }
    } catch {
      setLiveMode(false);
    }
  }, [activeProjectId]);

  useEffect(() => {
    void refreshLive();
  }, [refreshLive]);

  useEffect(() => {
    if (!liveMode) return;
    const es = new EventSource('/api/events/stream');
    const handler = (e: MessageEvent) => {
      try {
        const parsed = JSON.parse(e.data) as LoomEvent;
        setEvents((prev) => [...prev.slice(-49), parsed]);
        if (parsed.kind === 'backlog_planning') {
          setPlanningBacklog(true);
          setBacklogPhase('planning');
          setBacklogMsg(null);
        } else if (parsed.kind === 'backlog_planned') {
          setPlanningBacklog(false);
          setBacklogPhase('done');
          setBacklogMsg('Backlog planned & missions launched automatically.');
          void refreshLive(undefined, activeProjectId);
        } else if (parsed.mission_id === activeMissionId || parsed.kind === 'mission_created') {
          void refreshLive(activeMissionId);
        }
      } catch {
        // ignore malformed frames
      }
    };
    es.onmessage = handler;
    ['project_created', 'mission_created', 'run_started', 'run_done', 'rule_transition', 'tool_call', 'task_auto_retry', 'agent_asked', 'agent_answered', 'backlog_planning', 'backlog_planned', 'escalation_opened', 'escalation_resolved', 'mission_done', 'runner_switched'].forEach((k) => {
      es.addEventListener(k, handler as EventListener);
    });
    return () => es.close();
  }, [liveMode, activeMissionId, refreshLive]);

  const handleSwitchRunner = async (kind: string) => {
    setSwitchError(null);
    if (!liveMode) {
      setActiveRunner(kind);
      return;
    }
    try {
      const res = await loomApi.switchRunner(kind);
      setActiveRunner(res.active);
      setRunners(res.runners);
    } catch (err) {
      setSwitchError(err instanceof Error ? err.message : 'Failed to switch runner');
    }
  };

  const handleTogglePause = async () => {
    if (!liveMode) {
      setPaused((p) => !p);
      return;
    }
    const res = paused ? await loomApi.resumeScheduler() : await loomApi.pauseScheduler();
    setPaused(res.paused);
  };

  const handleTick = async () => {
    if (liveMode) {
      await loomApi.tickMission(activeMissionId);
      await refreshLive(activeMissionId);
      return;
    }
    // Demo step preview when Go daemon is not running yet.
    setDetail((prev) => {
      if (!prev) return prev;
      const nextTasks = prev.tasks.map((t) =>
        t.status === 'running' ? { ...t, status: 'done' as const } : t,
      );
      return { ...prev, tasks: nextTasks };
    });
  };

  const handleResolve = async (esc: Escalation, choice: string) => {
    if (liveMode) {
      await loomApi.resolveEscalation(esc.id, choice);
      await refreshLive(activeMissionId);
      return;
    }
    setDetail((prev) => {
      if (!prev) return prev;
      return {
        ...prev,
        escalations: prev.escalations.map((e) =>
          e.id === esc.id ? { ...e, status: 'resolved' as const, resolution: choice } : e,
        ),
        tasks: prev.tasks.map((t) =>
          t.id === esc.task_id
            ? { ...t, status: 'done' as const }
            : t.node_id === 'frontend'
              ? { ...t, status: 'running' as const }
              : t,
        ),
      };
    });
  };

  const handleCreateProject = async (payload: {
    name: string;
    pack_id: string;
    description: string;
    goal: string;
    autonomy: string;
    auto_plan_backlog: boolean;
  }) => {
    const p = await loomApi.createProject(payload);
    setActiveProjectId(p.id);
    if (payload.auto_plan_backlog) {
      setPlanningBacklog(true);
      setBacklogPhase('planning');
      setBacklogMsg(null);
    }
    await refreshLive(undefined, p.id);
    setView('canvas');
  };

  const handleDeleteProject = async (projectId: string, mode: 'remove' | 'purge', confirmName: string) => {
    await loomApi.deleteProject(projectId, mode, confirmName);
    setActiveProjectId('');
    setActiveMissionId('');
    setDetail(null);
    await refreshLive(undefined, '');
  };

  const handleCreateMission = async (title: string, packId: string, goal: string) => {
    if (liveMode) {
      const m = await loomApi.createMission({
        project_id: activeProjectId || undefined,
        title,
        pack_id: packId,
        goal,
      });
      await refreshLive(m.id, activeProjectId || undefined);
      setView('canvas');
    }
  };

  const handleRetryTask = async (taskId: string) => {
    if (!liveMode || !activeMissionId) return;
    await loomApi.retryTask(activeMissionId, taskId);
    await refreshLive(activeMissionId, activeProjectId || undefined);
  };

  const handlePlanAndLaunchBacklog = async () => {
    if (!liveMode || !activeProjectId) return;
    setPlanningBacklog(true);
    setBacklogPhase('planning');
    setBacklogMsg(null);
    try {
      const planned = await loomApi.planBacklog(activeProjectId);
      if (planned.items.length > 0) {
        setBacklogPhase('launching');
        const launched = await loomApi.launchBacklog(activeProjectId);
        setBacklogPhase('done');
        setBacklogMsg(`Planned ${planned.items.length} backlog items and launched ${launched.created.length} missions.`);
      } else {
        setBacklogPhase('done');
        setBacklogMsg('Backlog planned — open Vault to inspect 40-specs/BACKLOG.md.');
      }
      await refreshLive(undefined, activeProjectId);
    } catch (err) {
      setBacklogPhase('error');
      setBacklogMsg(err instanceof Error ? err.message : 'Backlog planning failed');
    } finally {
      setPlanningBacklog(false);
    }
  };

  const handleReindex = async () => {
    if (liveMode) {
      await loomApi.reindexVault();
      const ns = await loomApi.vaultNotes();
      setNotes(ns);
    }
  };

  const activeProject = projects.find((p) => p.id === activeProjectId) ?? null;
  const projectNotes = activeProject?.vault_path
    ? notes.filter((n) => n.path.startsWith(activeProject.vault_path) || (activeProject.dir_path && n.path.startsWith(activeProject.dir_path)))
    : notes;
  const openEscalation = detail?.escalations?.find((e) => e.status === 'open') ?? null;
  const zeroPct = detail ? Math.round(detail.efficiency.zero_token_ratio * 100) : 0;
  const estTotalTok = detail
    ? (detail.runs ?? []).reduce((a, r) => a + (r.est_tokens_in || 0) + (r.est_tokens_out || 0), 0)
    : 0;

  return (
    <div className="min-h-screen flex flex-col">
      <header
        className="sticky top-0 z-30 border-b backdrop-blur-md"
        style={{ background: 'color-mix(in srgb, var(--surface) 88%, transparent)', borderColor: 'var(--border)' }}
      >
        <div className="max-w-7xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-3">
          <div className="flex items-center gap-3 min-w-0">
            <div className="flex items-center gap-2 shrink-0">
              <div
                className="w-7 h-7 rounded-lg flex items-center justify-center font-display font-bold text-white text-sm"
                style={{ background: 'var(--accent)' }}
              >
                L
              </div>
              <span className="font-display font-bold tracking-tight">Loom</span>
            </div>

            {projects.length > 0 && (
              <div className="hidden sm:flex items-center gap-1">
                <select
                  aria-label="Select project"
                  value={activeProjectId}
                  onChange={(e) => {
                    const id = e.target.value;
                    setActiveProjectId(id);
                    if (liveMode) void refreshLive(undefined, id);
                  }}
                  className="rounded-lg px-2.5 py-1 text-xs font-mono surface-2 max-w-[170px] truncate"
                >
                  {projects.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
                <button
                  type="button"
                  aria-label="Remove or purge project"
                  title="Remove or purge project"
                  onClick={() => setDangerModalOpen(true)}
                  className="p-1.5 rounded-lg surface-2 hover:opacity-80"
                >
                  <Trash2 className="w-3.5 h-3.5" style={{ color: 'var(--text-muted)' }} />
                </button>
              </div>
            )}

            {missions.length > 0 && (
              <select
                aria-label="Select mission"
                value={activeMissionId}
                onChange={(e) => {
                  const id = e.target.value;
                  setActiveMissionId(id);
                  if (liveMode) void refreshLive(id, activeProjectId || undefined);
                }}
                className="hidden md:block rounded-lg px-2.5 py-1 text-xs font-mono surface-2 max-w-[170px] truncate"
              >
                {missions.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.title}
                  </option>
                ))}
              </select>
            )}

            <span
              className="hidden md:inline-flex items-center gap-1.5 text-[11px] font-mono px-2.5 py-1 rounded-full"
              style={{
                background: liveMode ? 'rgba(34,197,94,0.14)' : 'rgba(148,163,184,0.14)',
                color: liveMode ? 'var(--signal-ok)' : 'var(--text-muted)',
              }}
            >
              <span
                className="w-1.5 h-1.5 rounded-full"
                style={{ background: liveMode ? 'var(--signal-ok)' : 'var(--text-muted)' }}
              />
              {liveMode ? 'live' : 'preview'}
            </span>

            <span
              className="hidden lg:inline-flex text-[11px] font-mono px-2.5 py-1 rounded-full tabular-nums"
              style={{ background: 'var(--accent-soft)', color: 'var(--accent)' }}
            >
              {zeroPct}% 0-token · ~{estTotalTok >= 1000 ? `${(estTotalTok / 1000).toFixed(1)}k` : estTotalTok} tok
            </span>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              onClick={() => {
                setProjectPreset(undefined);
                setProjectModalOpen(true);
              }}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-medium text-white transition active:scale-95"
              style={{ background: 'var(--accent)' }}
            >
              <FolderPlus className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">New Project</span>
            </button>
            <select
              aria-label="Active CLI runner"
              value={activeRunner}
              onChange={(e) => void handleSwitchRunner(e.target.value)}
              className="rounded-lg px-2.5 py-1.5 text-xs font-mono surface-2 hover:opacity-90"
            >
              {runners.map((r) => (
                <option key={r.kind} value={r.kind} disabled={liveMode && !r.available}>
                  {r.kind}{r.available ? '' : ' (missing)'}
                </option>
              ))}
            </select>
            <button
              onClick={() => setPaletteOpen(true)}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs surface-2 hover:opacity-85"
            >
              <Command className="w-3.5 h-3.5" />
              <span className="hidden sm:inline font-mono">K</span>
            </button>
            <button
              onClick={handleTogglePause}
              aria-label={paused ? 'Resume scheduler' : 'Pause scheduler'}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-medium surface-2 hover:opacity-85"
            >
              {paused ? <Play className="w-3.5 h-3.5" /> : <Pause className="w-3.5 h-3.5" />}
              <span className="hidden sm:inline">{paused ? 'Resume' : 'Pause'}</span>
            </button>
            <button
              aria-label="Toggle theme"
              onClick={() => setDark((d) => !d)}
              className="p-1.5 rounded-lg surface-2 hover:opacity-85"
            >
              {dark ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
            </button>
          </div>
        </div>

        <nav className="max-w-7xl mx-auto px-4 sm:px-6 flex items-center gap-1 overflow-x-auto pb-2">
          {NAV_ITEMS.map((item) => {
            const active = view === item.id;
            return (
              <button
                key={item.id}
                onClick={() => setView(item.id)}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition whitespace-nowrap"
                style={{
                  background: active ? 'var(--accent-soft)' : 'transparent',
                  color: active ? 'var(--accent)' : 'var(--text-muted)',
                }}
              >
                <item.icon className="w-3.5 h-3.5" />
                {item.label}
              </button>
            );
          })}
        </nav>
      </header>

      <main className="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 py-5">
        {switchError && (
          <div
            className="mb-4 rounded-xl px-4 py-2.5 text-xs font-mono"
            style={{ background: 'rgba(244,63,94,0.12)', color: 'var(--signal-err)' }}
          >
            Runner switch error: {switchError}
          </div>
        )}
        {backlogMsg && (backlogPhase === 'done' || backlogPhase === 'error') && (
          <div
            className="mb-4 rounded-xl border px-4 py-3 text-xs flex flex-wrap items-center justify-between gap-3"
            style={{
              background: backlogPhase === 'error' ? 'rgba(244,63,94,0.10)' : 'rgba(34,197,94,0.10)',
              borderColor: backlogPhase === 'error' ? 'rgba(244,63,94,0.35)' : 'rgba(34,197,94,0.35)',
            }}
          >
            <div className="flex items-center gap-2 min-w-0">
              {backlogPhase === 'error' ? (
                <AlertCircle className="w-4 h-4 shrink-0" style={{ color: 'var(--signal-err)' }} />
              ) : (
                <CheckCircle2 className="w-4 h-4 shrink-0" style={{ color: 'var(--signal-ok)' }} />
              )}
              <span className="font-medium truncate">{backlogMsg}</span>
            </div>
            <div className="flex items-center gap-2 shrink-0">
              {backlogPhase === 'done' && (
                <button
                  onClick={() => setView('vault')}
                  className="px-2.5 py-1 rounded-lg font-semibold surface-2 hover:opacity-85 transition"
                >
                  Open Vault →
                </button>
              )}
              <button
                aria-label="Dismiss backlog status"
                onClick={() => {
                  setBacklogMsg(null);
                  setBacklogPhase('idle');
                }}
                className="px-1.5 py-1 rounded-lg opacity-70 hover:opacity-100"
              >
                ✕
              </button>
            </div>
          </div>
        )}
        {activeProject && liveMode && view === 'canvas' && (
          <div className="mb-4 surface rounded-xl px-4 py-3 space-y-2.5 text-xs">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2 font-mono" style={{ color: 'var(--text-muted)' }}>
                <span>autonomy: <strong style={{ color: 'var(--text)' }}>{activeProject.autonomy || 'smart-intake'}</strong></span>
                <span>·</span>
                <span>{activeProject.dir_path}</span>
              </div>
              <button
                disabled={planningBacklog}
                onClick={() => void handlePlanAndLaunchBacklog()}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg font-semibold text-white transition active:scale-95 disabled:opacity-75"
                style={{ background: 'var(--accent)' }}
              >
                {planningBacklog && <Loader2 className="w-3.5 h-3.5 animate-spin" />}
                {backlogPhase === 'planning'
                  ? `Planning (${backlogElapsed}s)…`
                  : backlogPhase === 'launching'
                    ? 'Launching Missions…'
                    : 'Re-plan Backlog'}
              </button>
            </div>
            {planningBacklog && (
              <div
                className="rounded-lg px-3 py-2.5 border flex flex-col sm:flex-row sm:items-center justify-between gap-2"
                style={{
                  background: 'var(--accent-soft)',
                  borderColor: 'rgba(99,102,241,0.3)',
                }}
              >
                <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
                  <span className="inline-flex items-center gap-1.5 font-medium">
                    {backlogPhase === 'planning' ? (
                      <Loader2 className="w-3.5 h-3.5 animate-spin" style={{ color: 'var(--accent)' }} />
                    ) : (
                      <CheckCircle2 className="w-3.5 h-3.5" style={{ color: 'var(--signal-ok)' }} />
                    )}
                    Planner writing BACKLOG.md, STRATEGY.md & DEC-001.md
                  </span>
                  <span
                    className="inline-flex items-center gap-1.5"
                    style={{ opacity: backlogPhase === 'launching' ? 1 : 0.6 }}
                  >
                    {backlogPhase === 'launching' ? (
                      <Loader2 className="w-3.5 h-3.5 animate-spin" style={{ color: 'var(--accent)' }} />
                    ) : (
                      <span className="w-1.5 h-1.5 rounded-full" style={{ background: 'var(--text-muted)' }} />
                    )}
                    Create Missions from BL-### items (0 tokens)
                  </span>
                </div>
                <span className="font-mono text-[11px] tabular-nums shrink-0" style={{ color: 'var(--text-muted)' }}>
                  {backlogElapsed}s elapsed · typically 30–90s
                </span>
              </div>
            )}
          </div>
        )}
        {view === 'canvas' && missions.length > 1 && (
          <section className="mb-4 surface rounded-xl p-3" aria-label="All backlogs overview">
            <div className="flex items-center justify-between mb-2 px-1">
              <span className="text-[11px] font-semibold uppercase tracking-wider" style={{ color: 'var(--text-muted)' }}>
                Backlog Queue — 1-Page View ({missions.filter((m) => m.status === 'done').length}/{missions.length} done)
              </span>
              <span className="text-[11px] font-mono tabular-nums" style={{ color: 'var(--text-muted)' }}>
                BL-001 locks DESIGN_SYSTEM.md · BL-002+ inherit
              </span>
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
              {missions.map((m) => {
                const selected = m.id === activeMissionId;
                const badge = m.title.match(/^(BL-\d+)/)?.[1] ?? m.id;
                const shortTitle = m.title.replace(/^BL-\d+\s*[—-]\s*/, '');
                const dotColor =
                  m.status === 'done'
                    ? 'var(--signal-ok)'
                    : m.status === 'failed'
                      ? 'var(--signal-err)'
                      : m.status === 'active'
                        ? 'var(--signal-run)'
                        : 'var(--text-muted)';
                return (
                  <button
                    key={m.id}
                    type="button"
                    onClick={() => void refreshLive(m.id, activeProjectId)}
                    className="text-left rounded-lg px-3 py-2 border transition flex items-center gap-2.5 min-h-[44px]"
                    style={{
                      background: selected ? 'var(--accent-soft)' : 'var(--bg-elevated, transparent)',
                      borderColor: selected ? 'var(--accent)' : 'var(--border)',
                    }}
                  >
                    <span className="w-2 h-2 rounded-full shrink-0" style={{ background: dotColor }} />
                    <span className="min-w-0 flex-1">
                      <span className="flex items-center justify-between gap-2">
                        <span className="font-mono text-[11px] font-semibold tabular-nums" style={{ color: selected ? 'var(--accent)' : 'var(--text-muted)' }}>
                          {badge}
                        </span>
                        <span className="text-[10px] uppercase tracking-wide" style={{ color: 'var(--text-muted)' }}>
                          {m.status}
                        </span>
                      </span>
                      <span className="block text-xs font-medium truncate" style={{ color: 'var(--text)' }}>
                        {shortTitle}
                      </span>
                    </span>
                  </button>
                );
              })}
            </div>
          </section>
        )}
        {view === 'canvas' && (
          detail ? (
            <MissionCanvas
              detail={detail}
              events={events}
              notes={projectNotes}
              onResolveEscalation={handleResolve}
              onRetryTask={handleRetryTask}
              onOpenVariants={() => setView('variants')}
              onOpenOutputs={() => setView('outputs')}
              onTick={handleTick}
              liveMode={liveMode}
            />
          ) : (
            <div className="surface rounded-2xl p-8 text-center max-w-2xl mx-auto mt-6">
              {!activeProject ? (
                <>
                  <div className="font-display text-xl font-semibold">Start by creating a project</div>
                  <p className="text-sm mt-2" style={{ color: 'var(--text-muted)' }}>
                    Projects are saved under <span className="font-mono">~/loom-projects/&lt;slug&gt;/</span> with their own Obsidian Vault and skills for <span className="font-mono">kiro</span>, <span className="font-mono">claude</span>, and <span className="font-mono">agy</span>.
                  </p>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 mt-6 text-left">
                    {packs.map((p) => (
                      <button
                        key={p.id}
                        onClick={() => {
                          setProjectPreset(p.id);
                          setProjectModalOpen(true);
                        }}
                        className="surface-2 rounded-xl p-4 hover:opacity-90 transition text-left"
                      >
                        <div className="font-display text-sm font-semibold">{p.title}</div>
                        <div className="text-xs mt-1" style={{ color: 'var(--text-muted)' }}>
                          {p.description}
                        </div>
                      </button>
                    ))}
                  </div>
                </>
              ) : (
                <>
                  <div className="font-mono text-xs px-2.5 py-1 rounded-full inline-block surface-2">
                    {activeProject.pack_id} · {activeProject.dir_path}
                  </div>
                  <div className="font-display text-xl font-semibold mt-3">{activeProject.name}</div>
                  {activeProject.description && (
                    <p className="text-sm mt-1.5" style={{ color: 'var(--text-muted)' }}>
                      {activeProject.description}
                    </p>
                  )}
                  <p className="text-xs font-mono mt-2" style={{ color: 'var(--text-muted)' }}>
                    Goal: {activeProject.goal}
                  </p>
                  <button
                    onClick={() => setPaletteOpen(true)}
                    className="mt-6 px-4 py-2 rounded-lg text-sm font-semibold text-white transition active:scale-95"
                    style={{ background: 'var(--accent)' }}
                  >
                    + Launch First Mission (⌘K)
                  </button>
                </>
              )}
            </div>
          )
        )}
        {view === 'flow' && (
          detail ? (
            <AgentFlow detail={detail} liveMode={liveMode} />
          ) : (
            <div className="surface rounded-2xl p-8 text-center text-sm" style={{ color: 'var(--text-muted)' }}>
              Create a project to see the live interactive Agent Relay Map.
            </div>
          )
        )}
        {view === 'variants' && (
          <VariantExplorer
            missionId={activeMissionId || undefined}
            liveMode={liveMode}
            openEscalation={openEscalation}
            onConfirmPick={async (esc, resolution) => {
              await handleResolve(esc, resolution);
              setView('canvas');
            }}
          />
        )}
        {view === 'vault' && (
          <VaultGraph
            key={activeProject?.id ?? 'none'}
            notes={projectNotes}
            liveMode={liveMode}
            onReindex={handleReindex}
          />
        )}
        {view === 'outputs' && (
          <OutputsView
            projectId={activeProject?.id}
            projectName={activeProject?.name}
            liveMode={liveMode}
            openSignoff={detail?.escalations?.find((e) => e.status === 'open' && e.task_id.endsWith(':human_signoff'))}
            onResolveEscalation={handleResolve}
          />
        )}
        {view === 'telemetry' && (
          detail ? (
            <TelemetryView detail={detail} events={events} notes={projectNotes} liveMode={liveMode} />
          ) : (
            <div className="surface rounded-2xl p-8 text-center text-sm" style={{ color: 'var(--text-muted)' }}>
              No telemetry recorded yet. Create a project and launch a mission to start tracking.
            </div>
          )
        )}
      </main>

      <CommandPalette
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        packs={packs}
        activeProject={activeProject}
        onNavigate={setView}
        onOpenNewProject={() => {
          setProjectPreset(undefined);
          setProjectModalOpen(true);
        }}
        onCreateMission={handleCreateMission}
      />
      <ProjectModal
        open={projectModalOpen}
        packs={packs}
        initialPackId={projectPreset}
        onClose={() => setProjectModalOpen(false)}
        onCreate={handleCreateProject}
      />
      <ProjectDangerModal
        open={dangerModalOpen}
        project={activeProject}
        onClose={() => setDangerModalOpen(false)}
        onConfirm={handleDeleteProject}
      />
    </div>
  );
}
export default App;
