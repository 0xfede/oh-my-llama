import { ChartBarIcon, ChevronDownIcon } from "@heroicons/react/24/outline";
import type { InferenceActivity, MessagePerformance } from "@/gotypes";

const integer = new Intl.NumberFormat(undefined);
const decimal = new Intl.NumberFormat(undefined, { maximumFractionDigits: 1 });

const phases: Record<InferenceActivity["phase"], string> = {
  waiting: "Preparing response",
  prefill: "Processing prompt",
  reasoning: "Reasoning",
  decode: "Generating response",
  tools: "Running tools",
};

function rate(tokens?: number, milliseconds?: number) {
  if (!tokens || tokens < 0 || !milliseconds || milliseconds < 0) return;
  return `${decimal.format((tokens * 1000) / milliseconds)} tokens/s`;
}

function duration(milliseconds?: number) {
  if (milliseconds == null) return;
  if (milliseconds < 1000) return `${integer.format(Math.round(milliseconds))} ms`;
  return `${decimal.format(milliseconds / 1000)} s`;
}

export function LiveModelPerformance({
  activity,
}: {
  activity: InferenceActivity;
}) {
  const { phase } = activity;
  const label = phases[phase];
  const speed = rate(activity.tokens, activity.durationMs);
  const total = phase === "prefill" ? (activity.total ?? 0) : 0;
  const tokens = activity.tokens ?? 0;
  const processed = tokens + (activity.cached ?? 0);

  return (
    <div className="space-y-2 rounded-xl bg-neutral-100/80 px-3 py-2 text-xs tabular-nums text-neutral-600 dark:bg-neutral-700/40 dark:text-neutral-300">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span role="status" className="inline-flex items-center gap-2 font-medium">
          <span className="h-1.5 w-1.5 rounded-full bg-blue-500 motion-safe:animate-pulse" aria-hidden="true" />
          {label}
        </span>
        {total > 0 && (
          <span>{integer.format(processed)} / {integer.format(total)} tokens</span>
        )}
        {phase !== "prefill" && tokens > 0 && (
          <span>{integer.format(tokens)} generated tokens</span>
        )}
        {speed && <span className="ml-auto">{speed}</span>}
      </div>
      {total > 0 && (
        <progress
          aria-label="Prompt processing progress"
          className="block h-1 w-full accent-blue-500"
          max={total}
          value={processed}
        />
      )}
    </div>
  );
}

export function TurnModelPerformance({ performance }: { performance: MessagePerformance }) {
  const generation = rate(performance.generatedTokens, performance.generationMs);
  const firstToken = duration(performance.firstTokenMs);
  const uncached = performance.cachedPromptTokens == null
    ? undefined
    : (performance.promptTokens ?? 0) - performance.cachedPromptTokens;
  const details = [
    ["Prompt processing", rate(uncached, performance.promptMs)],
    ["Generation", generation],
    ["Prompt tokens", performance.promptTokens && integer.format(performance.promptTokens)],
    ["Cached prompt tokens", performance.cachedPromptTokens && integer.format(performance.cachedPromptTokens)],
    ["Generated tokens", performance.generatedTokens && integer.format(performance.generatedTokens)],
    ["Time to first token", firstToken],
    ["Model load", performance.loadMs && duration(performance.loadMs)],
    ["Total time", duration(performance.totalMs)],
  ];

  return (
    <details
      className="group/performance self-start text-xs tabular-nums text-neutral-600 dark:text-neutral-300"
      onToggle={({ currentTarget }) => {
        if (currentTarget.open) currentTarget.scrollIntoView({ block: "nearest" });
      }}
    >
      <summary
        aria-label="Model performance"
        className="flex w-fit cursor-pointer list-none items-center gap-1.5 rounded-md px-1 py-1 hover:bg-neutral-100 focus-visible:outline focus-visible:outline-blue-500 dark:hover:bg-neutral-800 [&::-webkit-details-marker]:hidden"
      >
        <ChartBarIcon className="h-3.5 w-3.5" aria-hidden="true" />
        {[generation, firstToken && `${firstToken} to first token`].filter(Boolean).join(" · ") || "Performance"}
        <ChevronDownIcon className="h-3 w-3 group-open/performance:rotate-180" aria-hidden="true" />
      </summary>
      <dl className="mt-1 grid grid-cols-[auto_auto] gap-x-4 gap-y-1.5 rounded-xl bg-neutral-100/70 p-3 dark:bg-neutral-800/60">
        {details.map(([label, value]) => value ? (
          <div className="contents" key={label}>
            <dt>{label}</dt>
            <dd className="text-right font-medium">{value}</dd>
          </div>
        ) : null)}
      </dl>
    </details>
  );
}
