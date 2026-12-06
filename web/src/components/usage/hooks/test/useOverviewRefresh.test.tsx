// @vitest-environment happy-dom
import { act, useLayoutEffect } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { ApiError, fetchUsageOverview, fetchUsageOverviewComparisons } from '@/lib/api';
import { useUsageStatsStore } from '@/stores';
import { useUsageData, type UseUsageDataOptions } from '../useUsageData';
import { useUsageComparisonsData } from '../useUsageComparisonsData';
import { useSparklines } from '../useSparklines';

vi.mock('@/lib/api', async (original) => ({
  ...await original<typeof import('@/lib/api')>(),
  fetchUsageOverview: vi.fn(),
  fetchUsageOverviewComparisons: vi.fn(),
}));

const overview = vi.mocked(fetchUsageOverview);
const comparisons = vi.mocked(fetchUsageOverviewComparisons);
let root: Root;
let container: HTMLDivElement;
let refresh: () => Promise<unknown>;
const renders: string[] = [];

function Fixture({ options }: { options: UseUsageDataOptions }) {
  const summary = useUsageData(options);
  const comparison = useUsageComparisonsData(options);
  const spark = useSparklines(summary);
  const text = [summary.usage?.usage.total_requests, spark.requestsSparkline?.data.datasets[0].data[0], comparison.comparisons?.buckets[0]].join('/');
  useLayoutEffect(() => {
    refresh = () => Promise.all([summary.loadUsage(), comparison.loadComparisons()]);
    renders.push(text);
  });
  return <div>{text}</div>;
}

function respond(value: number) {
  overview.mockResolvedValueOnce({ usage: { total_requests: value }, summary: {}, series: { buckets: ['bucket'], requests: [value] } } as Awaited<ReturnType<typeof fetchUsageOverview>>);
  comparisons.mockResolvedValueOnce({ buckets: [String(value)] } as Awaited<ReturnType<typeof fetchUsageOverviewComparisons>>);
}

beforeEach(() => {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  vi.resetAllMocks();
  useUsageStatsStore.getState().clearUsageStats();
  container = document.createElement('div');
  root = createRoot(container);
  renders.length = 0;
});
afterEach(() => { act(() => root.unmount()); });

it('retains the last successful points during a same-query refresh, including a transient failure', async () => {
  respond(12);
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'a' }} />));
  expect(container.textContent).toBe('12/12/12');
  let reject!: (error: Error) => void;
  const pending = new Promise<never>((_, fail) => { reject = fail; });
  overview.mockReturnValueOnce(pending);
  comparisons.mockReturnValueOnce(pending);
  let finished!: Promise<unknown>;
  await act(async () => { finished = refresh().catch(() => undefined); });
  expect(container.textContent).toBe('12/12/12');
  await act(async () => { reject(new Error('offline')); await finished; });
  expect(container.textContent).toBe('12/12/12');
});

it('hides old values on the first render after a key or range change and ignores superseded replies', async () => {
  respond(11);
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'a' }} />));
  const oldSummary = overview.mock.results[0].value;
  const oldComparison = comparisons.mock.results[0].value;
  let release!: () => void;
  const gate = new Promise<void>((resolve) => { release = resolve; });
  overview.mockReturnValueOnce(gate.then(() => oldSummary));
  comparisons.mockReturnValueOnce(gate.then(() => oldComparison));
  renders.length = 0;
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'b' }} />));
  expect(renders.every((value) => value === '//')).toBe(true);
  respond(27);
  renders.length = 0;
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'b', range: '7d' }} />));
  expect(renders[0]).toBe('//');
  await act(async () => { release(); await gate; });
  expect(container.textContent).toBe('27/27/27');
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'b', range: '7d', enabled: false }} />));
  expect(container.textContent).toBe('//');
});

it('keeps a fresh cached range when a superseded fetch ignores cancellation', async () => {
  respond(13);
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'a' }} />));
  const cached = overview.mock.results[0].value;
  let release!: () => void;
  const gate = new Promise<void>((resolve) => { release = resolve; });
  overview.mockReturnValueOnce(gate.then(() => cached));
  comparisons.mockImplementationOnce(() => new Promise(() => {}));
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'b' }} />));
  comparisons.mockResolvedValueOnce({ buckets: ['13'] } as Awaited<ReturnType<typeof fetchUsageOverviewComparisons>>);
  await act(async () => root.render(<Fixture options={{ apiKeyId: 'a' }} />));
  await act(async () => { release(); await gate; });
  expect(overview).toHaveBeenCalledTimes(2);
  expect(container.textContent).toBe('13/13/13');
});

it('drops successful data when a refresh reports an expired session', async () => {
  const onAuthRequired = vi.fn();
  respond(3);
  await act(async () => root.render(<Fixture options={{ onAuthRequired }} />));
  const expired = new ApiError('expired', 401);
  overview.mockRejectedValueOnce(expired);
  comparisons.mockRejectedValueOnce(expired);
  await act(async () => { await refresh().catch(() => undefined); });
  expect(onAuthRequired).toHaveBeenCalled();
  expect(container.textContent).toBe('//');
});
