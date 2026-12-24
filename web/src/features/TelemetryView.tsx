import React, { useEffect, useMemo, useState } from 'react';
import { Activity, Cpu, FileCheck2, Layers, Repeat, Wrench } from 'lucide-react';
import { loomApi } from '../shared/api';
import { MarkdownView } from '../shared/MarkdownView';
import type { LoomEvent, MissionDetail, NoteIndex } from '../shared/types';

interface Props {
  detail: MissionDetail;
  events: LoomEvent[];
  notes: NoteIndex[];
  liveMode: boolean;
}

function fmtTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleTimeString([], { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

function fmtTok(n: number): string {
  if (n >= 1000) return `${(n / 1000).toFixed(1)}k`;
  return `${n}`;
}

function eventDetail(ev: LoomEvent): string {
  const p = ev.payload ?? {};
  if (p.detail != null) return String(p.detail);
  if (p.reason != null) return String(p.reason);
  if (p.err != null) return String(p.err);
  if (Array.isArray(p.gates)) {
    const failed = p.gates
      .filter((g) => g && typeof g === 'object' && (g as { passed?: boolean }).passed === false)
      .map((g) => {
        const gate = g as { gate?: string; reason?: string };
        return `${gate.gate ?? 'gate'}: ${gate.reason ?? 'failed'}`;
      });
    if (failed.length > 0) return failed.join('; ');
  }
  const outcome = p.outcome;
  return outcome != null ? String(outcome) : '';
}

export const TelemetryView: React.FC<Props> = ({ detail, events, notes, liveMode }) => {
  const runs = detail.runs ?? [];
  const failedTasks = (detail.tasks ?? []).filter((t) => t.status === 'failed' && t.last_error);
  const s = detail.efficiency;
  const [tab, setTab] = useState<'timeline' | 'tools' | 'decisions'>('timeline');
  const [history, setHistory] = useState<LoomEvent[]>([]);
  const [selectedDecision, setSelectedDecision] = useState<NoteIndex | null>(null);
  const [decisionContent, setDecisionContent] = useState('');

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

  // Merge historical + live SSE events without duplicates, newest first.
  const allEvents = useMemo(() => {
    const byId = new Map<number, LoomEvent>();
    history.forEach((e) => byId.set(e.id, e));
    events.forEach((e) => {
      if (!e.mission_id || e.mission_id === detail.mission.id) {
        byId.set(e.id, e);
      }
    });
    return [...byId.values()].sort(
      (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
    );
  }, [history, events, detail.mission.id]);

  const toolCalls = useMemo(
    () => allEvents.filter((e) => e.kind === 'tool_call'),
    [allEvents],
  );

  const decisions = useMemo(
    () =>
      notes.filter(
        (n) =>
          n.type === 'decision' ||
          n.path.toLowerCase().includes('50-decisions/'),
      ),
    [notes],
  );

  useEffect(() => {
    if (decisions.length > 0 && !selectedDecision) {
      setSelectedDecision(decisions[0]);
    }
  }, [decisions, selectedDecision]);

  useEffect(() => {
    if (!liveMode || !selectedDecision?.path) {
      setDecisionContent('');
      return;
    }
    loomApi
      .vaultNoteContent(selectedDecision.path)
      .then((r) => setDecisionContent(r.content))
      .catch(() => setDecisionContent(''));
  }, [liveMode, selectedDecision?.path]);

  const totalTokIn = useMemo(() => runs.reduce((acc, r) => acc + (r.est_tokens_in || 0), 0), [runs]);
  const totalTokOut = useMemo(() => runs.reduce((acc, r) => acc + (r.est_tokens_out || 0), 0), [runs]);
  const totalTok = totalTokIn + totalTokOut;

  const kpis = [
    { label: 'Est. Tokens Used', value: `~${fmtTok(totalTok)}`, sub: `${fmtTok(totalTokIn)} in / ${fmtTok(totalTokOut)} out`, icon: Layers },
    { label: '0-Token Gate Ratio', value: `${Math.round(s.zero_token_ratio * 100)}%`, sub: `${s.rule_transitions} rule / ${s.cli_transitions} CLI`, icon: Cpu },
    { label: 'Session Reuse Rate', value: `${Math.round(s.session_reuse_rate * 100)}%`, sub: `${s.resumed_runs} of ${s.total_runs} resumed`, icon: Repeat },
    { label: 'Tool Calls Logged', value: `${toolCalls.length}`, sub: `packet ${(s.median_packet_bytes / 1024).toFixed(1)} KB med.`, icon: Activity },
  ];

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
        {kpis.map((k) => (
          <div key={k.label} className="surface rounded-2xl p-4">
            <div className="flex items-center justify-between text-xs" style={{ color: 'var(--text-muted)' }}>
              <span>{k.label}</span>
              <k.icon className="w-4 h-4" style={{ color: 'var(--accent)' }} />
            </div>
            <div className="font-display text-2xl font-bold mt-2 tabular-nums">{k.value}</div>
            <div className="text-xs font-mono mt-1" style={{ color: 'var(--text-muted)' }}>{k.sub}</div>
          </div>
        ))}
      </div>

      {failedTasks.length > 0 && (
        <div className="surface rounded-2xl p-4 space-y-2" style={{ border: '1px solid var(--signal-err)' }}>
          <div className="font-display text-sm font-semibold" style={{ color: 'var(--signal-err)' }}>
            Failed Tasks ({failedTasks.length})
          </div>
          {failedTasks.map((t) => (
            <div key={t.id} className="text-xs font-mono break-all">
              <span className="font-semibold">{t.node_id}</span>
              <span style={{ color: 'var(--text-muted)' }}> · {t.id} · attempts {t.attempt_count}: </span>
              {t.last_error}
            </div>
          ))}
        </div>
      )}

      <div className="surface rounded-2xl p-5 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="font-display text-sm font-semibold">
            Activity, Tool Calls & Decisions
          </div>
          <div className="flex items-center gap-1 p-1 rounded-xl surface-2 text-xs">
            <button
              onClick={() => setTab('timeline')}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg font-medium transition"
              style={{
                background: tab === 'timeline' ? 'var(--accent)' : 'transparent',
                color: tab === 'timeline' ? '#fff' : 'var(--text-muted)',
              }}
            >
              <Activity className="w-3.5 h-3.5" />
              Timeline ({allEvents.length})
            </button>
            <button
              onClick={() => setTab('tools')}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg font-medium transition"
              style={{
                background: tab === 'tools' ? 'var(--accent)' : 'transparent',
                color: tab === 'tools' ? '#fff' : 'var(--text-muted)',
              }}
            >
              <Wrench className="w-3.5 h-3.5" />
              Tool Calls ({toolCalls.length})
            </button>
            <button
              onClick={() => setTab('decisions')}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg font-medium transition"
              style={{
                background: tab === 'decisions' ? 'var(--accent)' : 'transparent',
                color: tab === 'decisions' ? '#fff' : 'var(--text-muted)',
              }}
            >
              <FileCheck2 className="w-3.5 h-3.5" />
              Decisions ({decisions.length})
            </button>
          </div>
        </div>

        {tab === 'timeline' && (
          allEvents.length === 0 ? (
            <div className="text-xs font-mono py-4" style={{ color: 'var(--text-muted)' }}>
              No events recorded yet for this mission.
            </div>
          ) : (
            <div className="space-y-1.5 max-h-80 overflow-y-auto font-mono text-xs pr-1">
              {allEvents.map((ev) => (
                <div key={ev.id} className="surface-2 rounded-lg px-3 py-2 flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <span className="font-semibold" style={{ color: ev.kind === 'tool_call' ? 'var(--signal-run)' : ev.kind === 'gate_failed' || ev.kind === 'run_failed' ? 'var(--signal-err)' : ev.kind === 'rule_transition' ? 'var(--signal-ok)' : 'var(--accent)' }}>
                      {ev.kind}
                    </span>{' '}
                    <span style={{ color: 'var(--text-muted)' }}>
                      {String(ev.payload?.node ?? ev.task_id ?? ev.mission_id)}
                    </span>
                    {eventDetail(ev) && (
                      <div className="text-[11px] opacity-85 break-all mt-0.5">
                        {eventDetail(ev)}
                      </div>
                    )}
                  </div>
                  <span className="shrink-0 tabular-nums" style={{ color: 'var(--text-muted)' }}>
                    {fmtTime(ev.created_at)}
                  </span>
                </div>
              ))}
            </div>
          )
        )}

        {tab === 'tools' && (
          toolCalls.length === 0 ? (
            <div className="text-xs font-mono py-4" style={{ color: 'var(--text-muted)' }}>
              No tool calls captured yet (live tool streaming records every tool invocation during new CLI runs).
            </div>
          ) : (
            <div className="overflow-x-auto max-h-80 overflow-y-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr style={{ color: 'var(--text-muted)' }}>
                    <th className="px-3 py-2 font-medium">Time</th>
                    <th className="px-3 py-2 font-medium">Role / Node</th>
                    <th className="px-3 py-2 font-medium">Tool</th>
                    <th className="px-3 py-2 font-medium">Detail</th>
                  </tr>
                </thead>
                <tbody>
                  {toolCalls.map((ev) => (
                    <tr key={ev.id} className="border-t" style={{ borderColor: 'var(--border)' }}>
                      <td className="px-3 py-2 font-mono tabular-nums whitespace-nowrap" style={{ color: 'var(--text-muted)' }}>
                        {fmtTime(ev.created_at)}
                      </td>
                      <td className="px-3 py-2 font-mono whitespace-nowrap">
                        {String(ev.payload?.role ?? '—')} · {String(ev.payload?.node ?? '—')}
                      </td>
                      <td className="px-3 py-2 font-mono whitespace-nowrap" style={{ color: 'var(--signal-run)' }}>
                        {String(ev.payload?.tool ?? 'cli_tool')}
                      </td>
                      <td className="px-3 py-2 font-mono text-[11px] max-w-md truncate">
                        {String(ev.payload?.detail ?? '')}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )
        )}

        {tab === 'decisions' && (
          decisions.length === 0 ? (
            <div className="text-xs font-mono py-4" style={{ color: 'var(--text-muted)' }}>
              No decision records found yet in vault/50-decisions/.
            </div>
          ) : (
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-3">
              <div className="space-y-1.5">
                {decisions.map((d) => {
                  const active = selectedDecision?.path === d.path;
                  return (
                    <button
                      key={d.path}
                      onClick={() => setSelectedDecision(d)}
                      className="w-full text-left px-3 py-2.5 rounded-xl transition"
                      style={{
                        background: active ? 'var(--accent-soft)' : 'var(--surface-2)',
                        border: `1px solid ${active ? 'var(--accent)' : 'transparent'}`,
                      }}
                    >
                      <div className="font-mono text-xs font-semibold">{d.note_id}</div>
                      <div className="text-[11px] mt-0.5 line-clamp-2" style={{ color: 'var(--text-muted)' }}>
                        {d.summary}
                      </div>
                    </button>
                  );
                })}
              </div>
              <div className="lg:col-span-2 surface-2 rounded-xl p-4 max-h-96 overflow-y-auto">
                {decisionContent ? (
                  <MarkdownView content={decisionContent} />
                ) : (
                  <div className="text-xs font-mono" style={{ color: 'var(--text-muted)' }}>
                    Select a decision to inspect reasoning and assumptions.
                  </div>
                )}
              </div>
            </div>
          )
        )}
      </div>

      <div className="surface rounded-2xl overflow-hidden">
        <div className="px-5 py-3.5 border-b font-display text-sm font-semibold" style={{ borderColor: 'var(--border)' }}>
          CLI Runs & Role-Scoped Skills
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr style={{ color: 'var(--text-muted)' }}>
                <th className="px-5 py-2.5 font-medium">Run</th>
                <th className="px-5 py-2.5 font-medium">Runner</th>
                <th className="px-5 py-2.5 font-medium">Tier</th>
                <th className="px-5 py-2.5 font-medium">Session</th>
                <th className="px-5 py-2.5 font-medium">Packet</th>
                <th className="px-5 py-2.5 font-medium">Est. Tokens</th>
                <th className="px-5 py-2.5 font-medium">Duration</th>
                <th className="px-5 py-2.5 font-medium">Skills</th>
              </tr>
            </thead>
            <tbody>
              {runs.length === 0 ? (
                <tr>
                  <td colSpan={8} className="px-5 py-6 text-center" style={{ color: 'var(--text-muted)' }}>
                    No CLI runs recorded yet.
                  </td>
                </tr>
              ) : (
                runs.map((r) => (
                  <tr key={r.id} className="border-t" style={{ borderColor: 'var(--border)' }}>
                    <td className="px-5 py-3 font-mono">{r.id}</td>
                    <td className="px-5 py-3 font-mono">{r.runner_kind}</td>
                    <td className="px-5 py-3 font-mono">{r.model_tier}</td>
                    <td className="px-5 py-3 font-mono">{r.resumed ? 'resumed' : 'cold'}</td>
                    <td className="px-5 py-3 font-mono tabular-nums">{(r.packet_bytes / 1024).toFixed(1)} KB</td>
                    <td className="px-5 py-3 font-mono tabular-nums">
                      ~{fmtTok((r.est_tokens_in || 0) + (r.est_tokens_out || 0))}{' '}
                      <span style={{ color: 'var(--text-muted)' }}>({r.est_tokens_in}/{r.est_tokens_out})</span>
                    </td>
                    <td className="px-5 py-3 font-mono tabular-nums">{(r.duration_ms / 1000).toFixed(1)}s</td>
                    <td className="px-5 py-3">
                      <div className="flex flex-wrap gap-1">
                        {(r.skills_used ?? []).map((sk) => (
                          <span key={sk} className="px-1.5 py-0.5 rounded surface-2 font-mono text-[10px]">
                            {sk}
                          </span>
                        ))}
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
