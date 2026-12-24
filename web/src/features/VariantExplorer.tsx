import React, { useEffect, useState } from 'react';
import {
  ArrowRight,
  Check,
  ChevronLeft,
  ChevronRight,
  Hand,
  Maximize2,
  Monitor,
  Smartphone,
  Tablet,
  X,
} from 'lucide-react';
import { loomApi } from '../shared/api';
import type { Escalation, StyleDials } from '../shared/types';

interface Props {
  missionId?: string;
  liveMode?: boolean;
  openEscalation?: Escalation | null;
  onConfirmPick?: (esc: Escalation, resolution: string) => void;
}

interface RealVariant {
  name: string;
  kind: 'html' | 'png';
  url: string;
}

interface VariantCard {
  id: string;
  name: string;
  world: string;
  summary: string;
  html: string;
}

const VARIANTS: VariantCard[] = [
  {
    id: 'variant-obsidian',
    name: 'Obsidian Studio',
    world: 'Precision dark console · Geometric',
    summary: 'Deep slate surfaces, violet signal focus, crisp hairline borders.',
    html: `<!doctype html><html><body style="margin:0;font-family:Inter,system-ui,sans-serif;background:#0b0d12;color:#f1f5f9;padding:20px">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
        <strong style="letter-spacing:-0.02em">Loom Studio</strong>
        <span style="font-size:11px;padding:4px 10px;border-radius:99px;background:rgba(124,92,252,.2);color:#c4b5fd">67% 0-token</span>
      </div>
      <div style="background:#131722;border:1px solid rgba(255,255,255,.08);border-radius:14px;padding:16px">
        <div style="font-size:12px;color:#94a3b8">Active Mission</div>
        <div style="font-size:18px;font-weight:700;margin:4px 0 12px">Market Entry Report</div>
        <button onclick="this.textContent='Approved ✓';this.style.background='#16a34a'" style="border:0;background:#7c5cfc;color:#fff;padding:8px 14px;border-radius:9px;font-weight:600;cursor:pointer">Pick Direction</button>
      </div></body></html>`,
  },
  {
    id: 'variant-editorial',
    name: 'Warm Editorial',
    world: 'Calm paper canvas · Serif display',
    summary: 'Warm ivory paper, high-contrast ink, generous reading rhythm.',
    html: `<!doctype html><html><body style="margin:0;font-family:Georgia,serif;background:#faf7f2;color:#1c1917;padding:20px">
      <div style="display:flex;justify-content:space-between;align-items:center;border-bottom:1px solid #e7e0d6;padding-bottom:10px;margin-bottom:16px">
        <span style="font-size:17px;font-weight:700">Loom Journal</span>
        <span style="font-family:system-ui;font-size:11px;color:#78716c">Issue 04</span>
      </div>
      <div style="font-size:21px;line-height:1.25;margin-bottom:10px">Market Entry Report</div>
      <p style="font-family:system-ui;font-size:13px;line-height:1.5;color:#57534e;margin:0 0 14px">Triangulated insights backed by 12 atomic Obsidian notes.</p>
      <button onclick="this.textContent='Selected';this.style.background='#1c1917';this.style.color='#faf7f2'" style="font-family:system-ui;border:1px solid #1c1917;background:transparent;color:#1c1917;padding:8px 14px;border-radius:4px;font-weight:600;cursor:pointer">Choose Paper</button>
      </body></html>`,
  },
  {
    id: 'variant-signal',
    name: 'Brutalist Signal',
    world: 'Expressive high-contrast · Mono',
    summary: 'Stark monochrome grid, bold borders, electric lime action state.',
    html: `<!doctype html><html><body style="margin:0;font-family:ui-monospace,SFMono-Regular,monospace;background:#f4f4f5;color:#09090b;padding:18px">
      <div style="border:2px solid #09090b;padding:14px;background:#fff;box-shadow:4px 4px 0 #09090b">
        <div style="font-size:11px;font-weight:700;text-transform:uppercase;margin-bottom:6px">MSN-004 // MARKET</div>
        <div style="font-size:17px;font-weight:800;margin-bottom:12px">COMPETITOR SWEEP</div>
        <button onclick="this.textContent='LOCKED IN';this.style.background='#09090b';this.style.color='#bef264'" style="border:2px solid #09090b;background:#bef264;color:#09090b;padding:7px 12px;font-weight:800;cursor:pointer">LOCK VARIANT →</button>
      </div></body></html>`,
  },
];

export const VariantExplorer: React.FC<Props> = ({ missionId, liveMode, openEscalation, onConfirmPick }) => {
  const [picked, setPicked] = useState<string>('variant-obsidian');
  const [note, setNote] = useState<string>('');
  const [viewport, setViewport] = useState<'compare' | '360' | '768' | '1280'>('compare');
  const [realVariants, setRealVariants] = useState<RealVariant[]>([]);
  const [fullscreen, setFullscreen] = useState<{ title: string; kind: 'html' | 'png'; url?: string; srcDoc?: string; id: string } | null>(null);
  const [dials, setDials] = useState<StyleDials>({
    energy: 'balanced',
    density: 'comfortable',
    motion: 'tactile',
    typography: 'geometric',
    palette_mode: 'dark-studio',
  });

  useEffect(() => {
    if (!liveMode || !missionId) {
      setRealVariants([]);
      return;
    }
    loomApi
      .missionVariants(missionId)
      .then((list) => {
        setRealVariants(list);
        const firstPickable = list.find((v) => v.name.toLowerCase() !== 'index.html');
        if (firstPickable) setPicked(firstPickable.name);
      })
      .catch(() => setRealVariants([]));
  }, [liveMode, missionId]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setFullscreen(null);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const frameWidth =
    viewport === '360' ? '360px' : viewport === '768' ? '768px' : '100%';
  const overviewFile = realVariants.find((v) => v.name.toLowerCase() === 'index.html') ?? null;
  const pickableVariants = realVariants.filter((v) => v.name.toLowerCase() !== 'index.html');
  const usingReal = pickableVariants.length > 0;

  const openRealIdx = fullscreen && usingReal
    ? pickableVariants.findIndex((r) => r.name === fullscreen.id)
    : -1;

  return (
    <div className="space-y-4">
      {openEscalation && onConfirmPick && (
        <div
          className="rounded-2xl border p-4 space-y-3"
          style={{
            background: 'rgba(245,158,11,0.10)',
            borderColor: 'rgba(245,158,11,0.40)',
          }}
        >
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div className="flex items-start gap-2.5">
              <Hand className="w-5 h-5 shrink-0 mt-0.5" style={{ color: 'var(--signal-warn)' }} />
              <div>
                <div className="text-sm font-semibold">
                  Decision needed · Pick a direction below
                </div>
                <p className="text-xs opacity-85 mt-0.5">
                  1) Click <span className="font-mono font-semibold">Pick</span> on the card you like · 2) Add optional tweaks or token-mix notes · 3) Click <span className="font-mono font-semibold">Confirm & Continue</span> to unlock the next stage.
                </p>
              </div>
            </div>
            <button
              onClick={() => {
                const dialStr = `energy:${dials.energy},density:${dials.density},motion:${dials.motion},typography:${dials.typography},palette_mode:${dials.palette_mode}`;
                const payload = note.trim()
                  ? `picked=${picked}; dials=${dialStr}; notes=${note.trim()}`
                  : `picked=${picked}; dials=${dialStr}`;
                onConfirmPick(openEscalation, payload);
                setNote('');
              }}
              className="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold text-white shrink-0 transition active:scale-95"
              style={{ background: 'var(--accent)' }}
            >
              Confirm “{picked}” & Continue
              <ArrowRight className="w-3.5 h-3.5" />
            </button>
          </div>
          <input
            value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder="Optional note: e.g. keep layout A, use warmer palette from B, bigger heading…"
            className="w-full rounded-xl px-3 py-2 text-xs surface focus:outline-none focus:ring-2"
          />
        </div>
      )}

      <div className="surface rounded-2xl p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="font-display text-lg font-semibold">Variant Explorer</h2>
            <span
              className="text-[11px] font-mono px-2 py-0.5 rounded-full"
              style={{
                background: usingReal ? 'rgba(34,197,94,0.14)' : 'var(--surface-2)',
                color: usingReal ? 'var(--signal-ok)' : 'var(--text-muted)',
              }}
            >
              {usingReal ? `${pickableVariants.length} variants` : 'sample preview'}
            </span>
          </div>
          <p className="text-sm mt-0.5" style={{ color: 'var(--text-muted)' }}>
            Compare distinct directions from FigCraft headless MCP / HTML previews before frontend build runs.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {overviewFile && (
            <button
              type="button"
              onClick={() =>
                setFullscreen({
                  id: overviewFile.name,
                  title: 'All Variants Overview (index.html)',
                  kind: 'html',
                  url: overviewFile.url,
                })
              }
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium surface-2 hover:opacity-85 transition"
            >
              <Maximize2 className="w-3.5 h-3.5" />
              Open Full Gallery
            </button>
          )}
          <div className="flex flex-wrap items-center gap-1.5 surface-2 p-1 rounded-xl">
          {(
            [
              { id: 'compare', label: 'Compare', icon: null },
              { id: '360', label: '360', icon: Smartphone },
              { id: '768', label: '768', icon: Tablet },
              { id: '1280', label: '1280', icon: Monitor },
            ] as const
          ).map((item) => (
            <button
              key={item.id}
              onClick={() => setViewport(item.id)}
              className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-medium transition"
              style={{
                background: viewport === item.id ? 'var(--accent)' : 'transparent',
                color: viewport === item.id ? '#fff' : 'var(--text-muted)',
              }}
            >
              {item.icon && <item.icon className="w-3.5 h-3.5" />}
              {item.label}
            </button>
          ))}
          </div>
        </div>
      </div>

      <div className="surface rounded-2xl p-4 grid grid-cols-2 sm:grid-cols-5 gap-3 text-xs">
        {(
          [
            ['energy', ['calm', 'balanced', 'expressive']],
            ['density', ['airy', 'comfortable', 'compact']],
            ['motion', ['still', 'subtle', 'tactile']],
            ['typography', ['editorial', 'geometric', 'humanist', 'mono-tech']],
            ['palette_mode', ['dark-studio', 'warm-paper', 'high-contrast', 'vivid-brand']],
          ] as const
        ).map(([key, options]) => (
          <label key={key} className="space-y-1">
            <span className="font-mono uppercase tracking-wider text-[10px]" style={{ color: 'var(--text-muted)' }}>
              {key.replace('_', ' ')}
            </span>
            <select
              value={dials[key]}
              onChange={(e) => setDials((prev) => ({ ...prev, [key]: e.target.value }))}
              className="w-full rounded-lg px-2 py-1.5 surface-2 text-xs focus-visible:outline-none focus-visible:ring-2"
              style={{ color: 'var(--text)' }}
            >
              {options.map((opt) => (
                <option key={opt} value={opt}>
                  {opt}
                </option>
              ))}
            </select>
          </label>
        ))}
      </div>

      <div
        className={
          viewport === 'compare'
            ? 'grid grid-cols-1 lg:grid-cols-3 gap-4'
            : 'flex flex-col items-center gap-4'
        }
      >
        {usingReal
          ? pickableVariants.map((v) => {
              const isPicked = picked === v.name;
              return (
                <div
                  key={v.name}
                  className="surface rounded-2xl overflow-hidden flex flex-col w-full"
                  style={{
                    maxWidth: viewport === 'compare' ? undefined : frameWidth,
                    borderColor: isPicked ? 'var(--accent)' : 'var(--border)',
                    boxShadow: isPicked ? '0 0 0 2px var(--accent-soft)' : undefined,
                  }}
                >
                  <div className="p-3.5 flex items-center justify-between gap-2 border-b" style={{ borderColor: 'var(--border)' }}>
                    <div className="min-w-0">
                      <div className="font-display text-sm font-semibold truncate">{v.name}</div>
                      <div className="text-[11px] font-mono" style={{ color: 'var(--text-muted)' }}>{v.kind.toUpperCase()} export</div>
                    </div>
                    <div className="flex items-center gap-1.5 shrink-0">
                      <button
                        type="button"
                        aria-label={`Fullscreen ${v.name}`}
                        title="Open fullscreen"
                        onClick={() => setFullscreen({ id: v.name, title: v.name, kind: v.kind, url: v.url })}
                        className="p-1.5 rounded-lg surface-2 hover:opacity-80 transition"
                      >
                        <Maximize2 className="w-3.5 h-3.5" />
                      </button>
                      <button
                        onClick={() => setPicked(v.name)}
                        className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-medium transition active:scale-95"
                        style={{
                          background: isPicked ? 'var(--accent)' : 'var(--surface-2)',
                          color: isPicked ? '#fff' : 'var(--text)',
                        }}
                      >
                        {isPicked && <Check className="w-3.5 h-3.5" />}
                        {isPicked ? 'Selected' : 'Pick'}
                      </button>
                    </div>
                  </div>
                  {v.kind === 'png' ? (
                    <button
                      type="button"
                      onClick={() => setFullscreen({ id: v.name, title: v.name, kind: 'png', url: v.url })}
                      className="w-full bg-black/15 hover:opacity-95 transition cursor-zoom-in"
                    >
                      <img src={v.url} alt={v.name} className="w-full h-80 object-contain" />
                    </button>
                  ) : (
                    <iframe
                      title={v.name}
                      sandbox="allow-scripts allow-same-origin"
                      src={v.url}
                      className="w-full h-80 border-0 bg-white"
                    />
                  )}
                </div>
              );
            })
          : VARIANTS.map((v) => {
          const isPicked = picked === v.id;
          return (
            <div
              key={v.id}
              className="surface rounded-2xl overflow-hidden flex flex-col w-full"
              style={{
                maxWidth: viewport === 'compare' ? undefined : frameWidth,
                borderColor: isPicked ? 'var(--accent)' : 'var(--border)',
                boxShadow: isPicked ? '0 0 0 2px var(--accent-soft)' : undefined,
              }}
            >
              <div className="p-3.5 flex items-center justify-between gap-2 border-b" style={{ borderColor: 'var(--border)' }}>
                <div>
                  <div className="font-display text-sm font-semibold">{v.name}</div>
                  <div className="text-[11px]" style={{ color: 'var(--text-muted)' }}>{v.world}</div>
                </div>
                <div className="flex items-center gap-1.5 shrink-0">
                  <button
                    type="button"
                    aria-label={`Fullscreen ${v.name}`}
                    title="Open fullscreen"
                    onClick={() => setFullscreen({ id: v.id, title: v.name, kind: 'html', srcDoc: v.html })}
                    className="p-1.5 rounded-lg surface-2 hover:opacity-80 transition"
                  >
                    <Maximize2 className="w-3.5 h-3.5" />
                  </button>
                  <button
                    onClick={() => setPicked(v.id)}
                    className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-medium transition active:scale-95"
                    style={{
                      background: isPicked ? 'var(--accent)' : 'var(--surface-2)',
                      color: isPicked ? '#fff' : 'var(--text)',
                    }}
                  >
                    {isPicked && <Check className="w-3.5 h-3.5" />}
                    {isPicked ? 'Selected' : 'Pick'}
                  </button>
                </div>
              </div>
              <iframe
                title={v.name}
                sandbox="allow-scripts"
                srcDoc={v.html}
                className="w-full h-64 border-0 bg-white"
              />
              <div className="px-3.5 py-2.5 text-xs" style={{ color: 'var(--text-muted)' }}>
                {v.summary}
              </div>
            </div>
          );
        })}
      </div>

      {fullscreen && (
        <div
          className="fixed inset-0 z-50 flex flex-col"
          style={{ background: 'rgba(6,8,12,0.92)', backdropFilter: 'blur(6px)' }}
          onClick={() => setFullscreen(null)}
        >
          <div
            className="flex items-center justify-between gap-3 px-4 sm:px-6 h-14 border-b shrink-0"
            style={{ background: 'var(--surface)', borderColor: 'var(--border)' }}
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center gap-3 min-w-0">
              <span className="font-display text-sm font-semibold truncate">{fullscreen.title}</span>
              <span className="text-[11px] font-mono px-2 py-0.5 rounded surface-2">{fullscreen.kind.toUpperCase()}</span>
            </div>
            <div className="flex items-center gap-2 shrink-0">
              {openRealIdx >= 0 && pickableVariants.length > 1 && (
                <>
                  <button
                    aria-label="Previous variant"
                    onClick={() => {
                      const prev = pickableVariants[(openRealIdx - 1 + pickableVariants.length) % pickableVariants.length];
                      setFullscreen({ id: prev.name, title: prev.name, kind: prev.kind, url: prev.url });
                    }}
                    className="p-1.5 rounded-lg surface-2 hover:opacity-80"
                  >
                    <ChevronLeft className="w-4 h-4" />
                  </button>
                  <button
                    aria-label="Next variant"
                    onClick={() => {
                      const next = pickableVariants[(openRealIdx + 1) % pickableVariants.length];
                      setFullscreen({ id: next.name, title: next.name, kind: next.kind, url: next.url });
                    }}
                    className="p-1.5 rounded-lg surface-2 hover:opacity-80"
                  >
                    <ChevronRight className="w-4 h-4" />
                  </button>
                </>
              )}
              {fullscreen.id.toLowerCase() !== 'index.html' && (
                <button
                  onClick={() => {
                    setPicked(fullscreen.id);
                    setFullscreen(null);
                  }}
                  className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-semibold text-white"
                  style={{ background: 'var(--accent)' }}
                >
                  <Check className="w-3.5 h-3.5" />
                  Select this variant
                </button>
              )}
              <button
                aria-label="Close fullscreen"
                onClick={() => setFullscreen(null)}
                className="p-1.5 rounded-lg surface-2 hover:opacity-80"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
          </div>
          <div className="flex-1 p-4 sm:p-6 overflow-auto flex items-center justify-center" onClick={(e) => e.stopPropagation()}>
            {fullscreen.kind === 'png' && fullscreen.url ? (
              <img src={fullscreen.url} alt={fullscreen.title} className="max-w-full max-h-full rounded-xl shadow-2xl object-contain" />
            ) : fullscreen.url ? (
              <iframe
                title={fullscreen.title}
                sandbox="allow-scripts allow-same-origin"
                src={fullscreen.url}
                className="w-full h-full min-h-[75vh] rounded-xl border-0 bg-white shadow-2xl"
              />
            ) : (
              <iframe
                title={fullscreen.title}
                sandbox="allow-scripts"
                srcDoc={fullscreen.srcDoc}
                className="w-full h-full min-h-[75vh] rounded-xl border-0 bg-white shadow-2xl"
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
};
